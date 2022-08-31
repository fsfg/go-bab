package forms

import (
    "fmt"
    "net/http"
    "net/url"
    "regexp"
    "strings"
)

// Form creates a custom form struct, embeds a url.Values object
type Form struct {
    url.Values
    Errors errors
}

// Valid returns true if there're no errors otherwise false
func (form *Form) Valid() bool {
    return len(form.Errors) == 0
}

// New initializes a form struct
func New(data url.Values) *Form {
    return &Form{
        data,
        errors(map[string][]string{}),
    }
}

// Required checks for required fields
func (form *Form) Required(fields ...string) {
    for _, field := range fields {
        value := form.Get(field)
        if strings.TrimSpace(value) == "" {
            form.Errors.Add(field, "This field cannot be blank")
        }
    }
}

// Has checks if form filed is in post and not empty
func (form *Form) Has(field string, req *http.Request) bool {
    x := req.Form.Get(field)
    if x == "" {
        return false
    }
    return true
}

// MinLength checks for string minimum length
func (form *Form) MinLength(field string, length int, req *http.Request) bool {
    x := req.Form.Get(field)
    if len(x) < length {
        fieldName := FormatFieldName(field)
        form.Errors.Add(
            field,
            fmt.Sprintf("%s must be at least %d characters long", fieldName, length),
        )
        return false
    }
    return true
}

// credits https://github.com/asaskevich/govalidator/blob/f21760c49a8d602d863493de796926d2a5c1138d/patterns.go
const Email string = "^(((([a-zA-Z]|\\d|[!#\\$%&'\\*\\+\\-\\/=\\?\\^_`{\\|}~]|[\\x{00A0}-\\x{D7FF}\\x{F900}-\\x{FDCF}\\x{FDF0}-\\x{FFEF}])+(\\.([a-zA-Z]|\\d|[!#\\$%&'\\*\\+\\-\\/=\\?\\^_`{\\|}~]|[\\x{00A0}-\\x{D7FF}\\x{F900}-\\x{FDCF}\\x{FDF0}-\\x{FFEF}])+)*)|((\\x22)((((\\x20|\\x09)*(\\x0d\\x0a))?(\\x20|\\x09)+)?(([\\x01-\\x08\\x0b\\x0c\\x0e-\\x1f\\x7f]|\\x21|[\\x23-\\x5b]|[\\x5d-\\x7e]|[\\x{00A0}-\\x{D7FF}\\x{F900}-\\x{FDCF}\\x{FDF0}-\\x{FFEF}])|(\\([\\x01-\\x09\\x0b\\x0c\\x0d-\\x7f]|[\\x{00A0}-\\x{D7FF}\\x{F900}-\\x{FDCF}\\x{FDF0}-\\x{FFEF}]))))*(((\\x20|\\x09)*(\\x0d\\x0a))?(\\x20|\\x09)+)?(\\x22)))@((([a-zA-Z]|\\d|[\\x{00A0}-\\x{D7FF}\\x{F900}-\\x{FDCF}\\x{FDF0}-\\x{FFEF}])|(([a-zA-Z]|\\d|[\\x{00A0}-\\x{D7FF}\\x{F900}-\\x{FDCF}\\x{FDF0}-\\x{FFEF}])([a-zA-Z]|\\d|-|\\.|_|~|[\\x{00A0}-\\x{D7FF}\\x{F900}-\\x{FDCF}\\x{FDF0}-\\x{FFEF}])*([a-zA-Z]|\\d|[\\x{00A0}-\\x{D7FF}\\x{F900}-\\x{FDCF}\\x{FDF0}-\\x{FFEF}])))\\.)+(([a-zA-Z]|[\\x{00A0}-\\x{D7FF}\\x{F900}-\\x{FDCF}\\x{FDF0}-\\x{FFEF}])|(([a-zA-Z]|[\\x{00A0}-\\x{D7FF}\\x{F900}-\\x{FDCF}\\x{FDF0}-\\x{FFEF}])([a-zA-Z]|\\d|-|_|~|[\\x{00A0}-\\x{D7FF}\\x{F900}-\\x{FDCF}\\x{FDF0}-\\x{FFEF}])*([a-zA-Z]|[\\x{00A0}-\\x{D7FF}\\x{F900}-\\x{FDCF}\\x{FDF0}-\\x{FFEF}])))\\.?$"
var rxEmail = regexp.MustCompile(Email)

// IsEmail checks for valid email address
func (form *Form) IsEmail(field string) {
    // TODO uppercase letters are not supported
    if !rxEmail.MatchString(form.Get(field)) {
        form.Errors.Add(field, "Invalid email address")
    }
}
