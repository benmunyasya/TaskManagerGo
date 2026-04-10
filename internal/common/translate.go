package common

import (
    "strings"
    "github.com/go-playground/validator/v10"
)

func TranslateValidationErrors(err error) []string {
    var messages []string
    if errs, ok := err.(validator.ValidationErrors); ok {
        for _, e := range errs {
            field := strings.ToLower(e.Field())
            switch e.Tag() {
            case "required":
                messages = append(messages, field+" is required")
            case "min":
                messages = append(messages, field+" must be at least "+e.Param()+" characters")
            case "max":
                messages = append(messages, field+" must be at most "+e.Param())
            case "gte":
                messages = append(messages, field+" must be in the future")
            default:
                messages = append(messages, field+" is invalid")
            }
        }
    } else {
        messages = append(messages, err.Error())
    }
    return messages
}
