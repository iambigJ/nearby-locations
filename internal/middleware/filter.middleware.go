package middleware

// import (
// 	"errors"
// 	"net/http"

// 	"github.com/gin-gonic/gin"
// )

// func ErrorHandlerFilter() gin.HandlerFunc {
// 	return func(c *gin.Context) {
// 		// Execute the pending handlers (controllers)
// 		c.Next()

// 		// After the handlers are done, check if any errors were attached
// 		if len(c.Errors) > 0 {
// 			// Get the last error that occurred
// 			err := c.Errors.Last().Err

// 			// Default to 500 Internal Server Error
// 			statusCode := http.StatusInternalServerError
// 			message := "Internal Server Error"

// 			// Check if it's our custom APIError
// 			var apiErr *APIError
// 			if errors.As(err, &apiErr) {
// 				statusCode = apiErr.StatusCode
// 				message = apiErr.Message
// 			} else {
// 				// If it's a standard Go error, you might want to log it
// 				// and just return the default 500 message to the user.
// 				message = err.Error() // Or keep it hidden for security
// 			}

// 			// Format the response (Just like a NestJS Exception Filter)
// 			c.JSON(statusCode, gin.H{
// 				"success": false,
// 				"error":   message,
// 				"path":    c.Request.URL.Path, // You can add metadata like NestJS
// 			})

// 			// Prevent any further writes to the response
// 			c.Abort()
// 		}
// 	}
// }
