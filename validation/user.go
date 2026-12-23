package validation

import (
    "errors"

    "github.com/go-playground/validator/v10"
)

func ValidationError(err error) map[string]string {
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

        case "len":
            errorsMap[field] = field + " harus terdiri dari 16 karakter"

        case "min":
            errorsMap[field] = field + " minimal 16 karakter"

        case "numeric":
            errorsMap[field] = field + " hanya boleh berisi angka"

        case "oneof":
            errorsMap[field] = field + " hanya boleh berisi siswa atau guru"
        }
    }

    return errorsMap
}