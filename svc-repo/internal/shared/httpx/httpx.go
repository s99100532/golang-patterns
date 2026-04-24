package httpx

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
)

type ErrorResponse struct {
	Error ErrorBody `json:"error"`
}

type ErrorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func JSONError(c *gin.Context, status int, code, message string) {
	c.JSON(status, ErrorResponse{Error: ErrorBody{Code: code, Message: message}})
}

// Common helpers
func BadRequest(c *gin.Context, message string) { JSONError(c, http.StatusBadRequest, "bad_request", message) }
func NotFound(c *gin.Context, message string)   { JSONError(c, http.StatusNotFound, "not_found", message) }
func Conflict(c *gin.Context, message string)   { JSONError(c, http.StatusConflict, "conflict", message) }
func Internal(c *gin.Context)                   { JSONError(c, http.StatusInternalServerError, "internal", "internal server error") }

// Is is a small helper so layers can avoid importing errors directly everywhere.
func Is(err, target error) bool { return errors.Is(err, target) }
