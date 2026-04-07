

func ErrorResponse(c *gin.Context, statusCode int, message string, err interface{}) {
    c.JSON(statusCode, Response{
        Success: false,
        Message: message,
        Error:   err,
    })
}