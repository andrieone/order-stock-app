// Package response writes the API's JSON envelopes.
//
//	success: { "data": ... }
//	error:   { "error": { "code": "...", "message": "...", "details": ... } }
package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type ErrorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Details any    `json:"details,omitempty"`
}

func OK(c *gin.Context, data any) { c.JSON(http.StatusOK, gin.H{"data": data}) }

func Created(c *gin.Context, data any) { c.JSON(http.StatusCreated, gin.H{"data": data}) }

func Error(c *gin.Context, status int, code, message string, details any) {
	c.AbortWithStatusJSON(status, gin.H{"error": ErrorBody{Code: code, Message: message, Details: details}})
}

func InternalError(c *gin.Context) {
	Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Something went wrong, please try again", nil)
}
