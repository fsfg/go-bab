package forms

import (
	"net/url"
	"slices"
	"testing"
)

type formData []struct {
	key   string
	value string
}

var formDataWithoutEmail = formData{
	{"first_name", "Marco"},
	{"last_name", "Melnik"},
}

var validEmail = formData{{"email", "mm@example.com"}}
var formDataWithValidEmail = slices.Concat(formDataWithoutEmail, validEmail)

var formDataWithInvalidEmail = slices.Concat(formDataWithoutEmail, formData{
	{"email", "garbage"},
})

func createFormValues(data formData) url.Values {
	values := url.Values{}
	for _, d := range data {
		values.Add(d.key, d.value)
	}
	return values
}

func TestNew(t *testing.T) {
	values := createFormValues(formDataWithoutEmail)
	form := New(values)

	got := form.Values.Get("first_name")
	expected := formDataWithoutEmail[0].value

	if got != expected {
		t.Errorf("invalid form value, got %s expected %s", got, expected)
	}
}

func TestForm_Required(t *testing.T) {
	values := createFormValues(formDataWithoutEmail)
	form := New(values)

	form.Required("email")

	if form.Errors.Get("email") == "" {
		t.Error("should fail but passed")
	}
}

func TestForm_Has(t *testing.T) {
	var valid bool

	form := New(createFormValues(formDataWithoutEmail))

	valid = form.Has("first_name")
	if !valid {
		t.Error("form treated as invalid but it has \"first_name\" field")
	}

	valid = form.Has("email")
	if valid {
		t.Error("form treated as valid but it has no \"email\" field")
	}

}

func TestForm_Valid(t *testing.T) {
	form := New(url.Values{})

	if !form.Valid() {
		t.Error("form treated as invalid but it's valid")
	}

	form.Errors.Add("email", "invalid")
	if form.Valid() {
		t.Error("form treated as valid but it's not")
	}
}

func TestForm_MinLength(t *testing.T) {
	var valid bool

	form := New(createFormValues(formDataWithoutEmail))

	form.MinLength("field_that_doesnot_exist", 6)
	if form.Valid() {
		t.Error("form shows min length for non-existent field")
	}

	firstName := "first_name"
	lastName := "last_name"

	valid = !form.MinLength(firstName, 3)
	if valid {
		t.Errorf("min length of %s should be %d but actual length is %d", firstName, 3, len(form.Values.Get(firstName)))
	}

	if form.MinLength(lastName, 13) {
		t.Errorf("min length of %s should be %d", lastName, 13)
	}
}

func TestForm_IsEmail_valid(t *testing.T) {
	var valid bool

	form := New(createFormValues(formDataWithValidEmail))

	valid = form.IsEmail("email")
	if !valid || !form.Valid() {
		t.Errorf("\"%s\" is a valid email address", form.Get("email"))
	}
}

func TestForm_IsEmail_invalid(t *testing.T) {
	var valid bool

	form := New(createFormValues(formDataWithInvalidEmail))

	valid = form.IsEmail("field_that_doesnot_exist")
	if valid || form.Valid() {
		t.Error("form shows valid email for non-existent field")
	}

	valid = form.IsEmail("email")
	if valid || form.Valid() {
		t.Errorf("\"%s\" is an invalid email address", form.Get("email"))
	}
}
