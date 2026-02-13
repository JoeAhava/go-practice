package main


import (
	"log"
	"reflect"
	"strings"
	"fmt"
	"strconv"
)

type CreateAccountRequest struct {
	Username string `validate:"required,min=3,max=20"`
	Email    string `validate:"required,email"`
	Password string `validate:"required,min=8"`
}

func Validate(dto any) []string {
	typeOfDto := reflect.TypeOf(dto)
	if typeOfDto.Kind() != reflect.Struct {
		return []string{fmt.Sprintf("validation can only be performed on structs, got %v", typeOfDto.Kind())}
	}

	var errors []string

	for i := 0; i < typeOfDto.NumField(); i++ {
		field := typeOfDto.Field(i)
		value := reflect.ValueOf(dto).Field(i).Interface()
		tag := field.Tag.Get("validate")

		if tag == "" {
			continue
		}

		rules := strings.Split(tag, ",")
		for _, rule := range rules {
			switch {
			case rule == "required":
				if isEmpty(value) {
					errors = append(errors, fmt.Sprintf("%s is required", field.Name))
				}
			case strings.HasPrefix(rule, "min="):
				minLength, _ := strconv.Atoi(strings.TrimPrefix(rule, "min="))
				if len(fmt.Sprintf("%v", value)) < minLength {
					errors = append(errors, fmt.Sprintf("%s must be at least %d characters long", field.Name, minLength))
				}
			case strings.HasPrefix(rule, "max="):
				maxLength, _ := strconv.Atoi(strings.TrimPrefix(rule, "max="))
				if len(fmt.Sprintf("%v", value)) > maxLength {
					errors = append(errors, fmt.Sprintf("%s must be at most %d characters long", field.Name, maxLength))
				}
			case rule == "email":
				if !isValidEmail(fmt.Sprintf("%v", value)) {
					errors = append(errors, fmt.Sprintf("%s must be a valid email address", field.Name))
				}
			}
		}
	}

	if len(errors) > 0 {
		return errors
	}

	
	return nil
}

func isValidEmail(email string) bool {	return strings.Contains(email, "@") && strings.Contains(email, ".")
}

func isEmpty(value any) bool {
	switch v := value.(type) {
	case string:
		return v == ""
	default:
		return false
	}
}

func main() {
	log.Println("Starting simple validation example...")
	
	request := CreateAccountRequest{
		Username: "jsmith",
		Email:    "",
		Password: "pass",
	}
	log.Println("Creating CreateAccountRequest with invalid data...", request)

	validationErrors := Validate(request)
	if len(validationErrors) > 0 {
		log.Printf("Validation errors: %v\n", validationErrors)
	} else {
		log.Println("Validation successful!")
	}

	log.Println("Finished simple validation example.")
}