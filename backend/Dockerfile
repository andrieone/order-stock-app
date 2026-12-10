# --- build stage -------------------------------------------------------------
FROM golang:1.24-alpine AS build
WORKDIR /src

# Download modules first so this layer is cached until go.mod/go.sum change.
COPY go.mod go.sum ./
RUN go mod download

COPY . .
# Static binary (no cgo) so it runs on a minimal base image.
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api

# --- runtime stage -----------------------------------------------------------
FROM alpine:3.22
# busybox wget (part of alpine) is used by the healthcheck.
RUN apk add --no-cache ca-certificates \
    && adduser -D -H -u 10001 app
USER app

COPY --from=build /out/api /usr/local/bin/api

ENV APP_ENV=production \
    PORT=8080
EXPOSE 8080

HEALTHCHECK --interval=5s --timeout=3s --start-period=10s --retries=5 \
    CMD wget -qO- http://127.0.0.1:8080/api/v1/health || exit 1

# Migrations are embedded in the binary and applied on startup.
ENTRYPOINT ["/usr/local/bin/api"]
