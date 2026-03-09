package utils

import (
	"fmt"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v3"
)



var Validator = validator.New()
func ParseAndValidate[T any](c fiber.Ctx) (*T, error) {
	var input T

	if err := c.Bind().Body(&input); err != nil {
		return nil, err
	}

	if err := Validator.Struct(input); err != nil {

		

	if validationErrors, ok := err.(validator.ValidationErrors); ok {
		errStr := ""
    for _, fieldErr := range validationErrors {
        errStr= errStr + fmt.Sprintf("Field '%s' failed on the '%s' rule\n", strings.ToLower(fieldErr.Field()), fieldErr.Tag() )
    }
		return nil, AppError{Message: errStr,Code: 400}
	}
	}
	
	return &input, nil
}

