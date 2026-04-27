// Package forms
package forms

import (
	"fmt"
	"net/url"
	"strings"

	"github.com/go-playground/validator/v10"
)

// Form custom form struct, embeds a url.Values object
type Form struct {
	url.Values
	Errors errors
	// use a single instance of Validate, it caches struct info
	// TODO: think of moving this on global level
	Validate *validator.Validate
}

// New initilizes a form struct
func New(data url.Values) *Form {
	return &Form{
		data,
		errors(map[string][]string{}),
		validator.New(validator.WithRequiredStructEnabled()),
	}
}

func (f *Form) Required(fields ...string) bool {
	required := true

	for _, field := range fields {
		value := f.Get(field)
		if strings.TrimSpace(value) == "" {
			f.Errors.Add(field, "Required")
			required = false
		}
	}

	return required
}

// Has checks if form field is in the form and not empty
func (f *Form) Has(field string) bool {
	x := f.Get(field)
	if x == "" {
		f.Errors.Add(field, "Cannot be blank")
		return false
	}
	return true
}

// Valid returns true if there are no errors
func (f *Form) Valid() bool {
	return len(f.Errors) == 0
}

func (f *Form) MinLength(field string, length int) bool {
	x := f.Get(field)
	if len(x) < length {
		f.Errors.Add(field, fmt.Sprintf("Must be at least %d characters long", length))
		return false
	}
	return true
}

func (f *Form) IsEmail(field string) bool {
	errs := f.Validate.Var(f.Get(field), "required,email")
	if errs != nil {
		f.Errors.Add(field, "Invalid email address")
		return false
	}
	return true
}
