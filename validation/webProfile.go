package validation

import (
    "errors"

    "github.com/go-playground/validator/v10"
)

func ValidationErrorWebProfile(err error) map[string]string {
    errorsMap := make(map[string]string)

    var validationErrors validator.ValidationErrors

    if !errors.As(err, &validationErrors) {
        errorsMap["general"] = err.Error()
        return errorsMap
    }

    for _, fieldErr := range validationErrors {
        field := fieldErr.Field()

        switch fieldErr.Tag() {
        case "required":
            errorsMap[field] = field + " wajib diisi"
        }
    }

    return errorsMap
}