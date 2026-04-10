package common

import (
    "github.com/gin-gonic/gin"
    "github.com/go-playground/validator/v10"
    "net/http"
)

var validate = validator.New()

// BindAndValidate binds JSON into a struct and validates it.
// If binding or validation fails, it sends a standardized error response and returns false.
func BindAndValidate(c *gin.Context, req interface{}) bool {
    if err := c.BindJSON(req); err != nil {
        Error(c, http.StatusBadRequest, ErrInvalidRequest, "invalid JSON body")
        return false
    }

    if err := validate.Struct(req); err != nil {
        messages := TranslateValidationErrors(err)
        ValidationError(c, http.StatusBadRequest, ErrInvalidRequest, messages)
        return false
    }

    return true
}
