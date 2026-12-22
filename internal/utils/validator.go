package utils

import "github.com/go-playground/validator/v10"

type ErrorResponse struct {
	Field string `json:"field"`
	Tag   string `json:"tag"`
	Value string `json:"value"`
}

var validate = validator.New()

func ValidateStruct(s interface{}) []*ErrorResponse {
	var errors []*ErrorResponse

	err := validate.Struct(s)

	if err != nil {
		for _, v := range err.(validator.ValidationErrors) {
			var element ErrorResponse

			element.Field = v.Field()
			element.Tag = v.Tag()
			element.Value = v.Param()

			errors = append(errors, &element)
		}
	}

	return errors
}
