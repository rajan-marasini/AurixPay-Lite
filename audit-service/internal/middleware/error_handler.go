package middleware

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
)

type ErrorResponse struct {
	Error   string `json:"error"`
	Success bool   `json:"success"`
}

func ErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		if len(c.Errors) > 0 {
			err := c.Errors.Last().Err

			status := http.StatusInternalServerError
			message := "internal server error"

			var httpErr *HTTPError
			if errors.As(err, &httpErr) {
				status = httpErr.Status
				message = httpErr.Message
			}

			if !c.Writer.Written() {
				c.JSON(status, ErrorResponse{
					Success: false,
					Error:   message,
				})
			}

			c.Abort()
		}
	}
}

type HTTPError struct {
	Status  int
	Message string
	Err     error
}

func (e *HTTPError) Error() string {
	if e.Err != nil {
		return e.Err.Error()
	}
	return e.Message
}

func NewHTTPError(status int, message string, err error) *HTTPError {
	return &HTTPError{
		Status:  status,
		Message: message,
		Err:     err,
	}
}

func AbortWithHTTPError(c *gin.Context, status int, message string, err error) {
	_ = c.Error(NewHTTPError(status, message, err))
	c.Abort()
}
