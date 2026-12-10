// Package handler translates HTTP requests into service calls and service
// results into JSON responses. It holds no business rules.
package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"reflect"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"

	"order-stock-app/backend/internal/domain"
	"order-stock-app/backend/internal/http/response"
)

// ConfigureValidation makes binding errors report JSON field names and
// rejects unknown JSON fields (catches client typos like "qty").
func ConfigureValidation() {
	binding.EnableDecoderDisallowUnknownFields = true
	if v, ok := binding.Validator.Engine().(*validator.Validate); ok {
		v.RegisterTagNameFunc(func(f reflect.StructField) string {
			name := strings.SplitN(f.Tag.Get("json"), ",", 2)[0]
			if name == "-" {
				return ""
			}
			return name
		})
	}
}

// writeError maps domain errors to HTTP responses. Anything unexpected is
// logged and returned as a generic 500 so internals never leak.
func writeError(c *gin.Context, err error) {
	var de *domain.Error
	if errors.As(err, &de) {
		response.Error(c, statusForKind(de.Kind), de.Code, de.Message, de.Details)
		return
	}
	slog.Error("unhandled error", "error", err, "method", c.Request.Method, "path", c.Request.URL.Path)
	response.InternalError(c)
}

func statusForKind(k domain.ErrorKind) int {
	switch k {
	case domain.KindValidation:
		return http.StatusBadRequest
	case domain.KindNotFound:
		return http.StatusNotFound
	case domain.KindConflict:
		return http.StatusConflict
	default:
		return http.StatusInternalServerError
	}
}

// bindJSON decodes and validates the body; on failure it writes a 400 and returns false.
func bindJSON(c *gin.Context, dst any) bool {
	err := c.ShouldBindJSON(dst)
	if err == nil {
		return true
	}

	var (
		verrs     validator.ValidationErrors
		typeErr   *json.UnmarshalTypeError
		syntaxErr *json.SyntaxError
	)
	switch {
	case errors.As(err, &verrs):
		details := make([]domain.FieldError, 0, len(verrs))
		for _, fe := range verrs {
			details = append(details, domain.FieldError{Field: fieldPath(fe), Message: validationMessage(fe)})
		}
		writeError(c, domain.NewValidationError("Request validation failed", details))
	case errors.As(err, &typeErr):
		writeError(c, domain.NewValidationError("Request validation failed", []domain.FieldError{
			{Field: typeErr.Field, Message: "must be " + jsonTypeName(typeErr.Type.Kind())},
		}))
	case errors.Is(err, io.EOF):
		writeError(c, domain.NewValidationError("Request body is required", nil))
	case errors.As(err, &syntaxErr), errors.Is(err, io.ErrUnexpectedEOF):
		writeError(c, domain.NewValidationError("Request body is not valid JSON", nil))
	default:
		// e.g. `json: unknown field "qty"`
		writeError(c, domain.NewValidationError("Invalid request body: "+strings.TrimPrefix(err.Error(), "json: "), nil))
	}
	return false
}

func jsonTypeName(k reflect.Kind) string {
	switch k {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return "an integer"
	case reflect.Float32, reflect.Float64:
		return "a number"
	case reflect.String:
		return "a string"
	case reflect.Bool:
		return "a boolean"
	case reflect.Slice, reflect.Array:
		return "an array"
	default:
		return "an object"
	}
}

// fieldPath turns "createOrderRequest.items[0].quantity" into "items[0].quantity".
func fieldPath(fe validator.FieldError) string {
	ns := fe.Namespace()
	if i := strings.Index(ns, "."); i >= 0 {
		return ns[i+1:]
	}
	return fe.Field()
}

func validationMessage(fe validator.FieldError) string {
	switch fe.Tag() {
	case "required":
		return "is required"
	case "min":
		if fe.Kind() == reflect.Slice || fe.Kind() == reflect.String {
			return fmt.Sprintf("must have at least %s item(s)/character(s)", fe.Param())
		}
		return "must be at least " + fe.Param()
	case "max":
		if fe.Kind() == reflect.Slice || fe.Kind() == reflect.String {
			return fmt.Sprintf("must have at most %s item(s)/character(s)", fe.Param())
		}
		return "must be at most " + fe.Param()
	case "gt":
		return "must be greater than " + fe.Param()
	case "oneof":
		return "must be one of: " + fe.Param()
	default:
		return "is invalid"
	}
}

// parseID reads a positive integer path parameter; on failure it writes a 400.
func parseID(c *gin.Context, param string) (int64, bool) {
	id, err := strconv.ParseInt(c.Param(param), 10, 64)
	if err != nil || id <= 0 {
		writeError(c, domain.NewValidationError("Invalid "+param+": must be a positive integer", nil))
		return 0, false
	}
	return id, true
}
