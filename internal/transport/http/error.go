package httpserver

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	apperror "github.com/c4forge/server-c4auth/internal/platform/error"
)

// ErrorResponse HTTP 统一错误响应。
type ErrorResponse struct {
	Status  string `json:"status"`
	Message string `json:"message"`
}

func convertError(err error) (int, ErrorResponse) {
	if err == nil {
		return http.StatusOK, ErrorResponse{}
	}
	var appErr *apperror.Error
	if errors.As(err, &appErr) {
		message := appErr.Message
		if message == "" {
			message = "系统异常"
		}
		return httpStatus(appErr.Type), ErrorResponse{
			Status:  appErr.Type.String(),
			Message: message,
		}
	}
	return http.StatusInternalServerError, ErrorResponse{
		Status:  apperror.TypeInternal.String(),
		Message: "系统异常",
	}
}

func httpStatus(errorType apperror.Type) int {
	switch errorType {
	case apperror.TypeBusinessRule:
		return http.StatusBadRequest
	case apperror.TypeUnauthorized:
		return http.StatusUnauthorized
	case apperror.TypeForbidden:
		return http.StatusForbidden
	case apperror.TypeNotFound:
		return http.StatusNotFound
	case apperror.TypeValidation:
		return http.StatusUnprocessableEntity
	case apperror.TypeRateLimit:
		return http.StatusTooManyRequests
	case apperror.TypeInternal:
		return http.StatusInternalServerError
	case apperror.TypeDependency:
		return http.StatusBadGateway
	case apperror.TypeDependencyTimeout:
		return http.StatusGatewayTimeout
	default:
		return http.StatusInternalServerError
	}
}

func writeErrorResponse(c *gin.Context, err error) {
	if c.Writer.Written() {
		return
	}
	status, body := convertError(err)
	c.JSON(status, body)
}

// ErrorMiddleware 将处理器中记录的错误转换为统一 HTTP 错误响应。
func ErrorMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()
		if len(c.Errors) == 0 {
			return
		}
		writeErrorResponse(c, c.Errors.Last().Err)
	}
}
