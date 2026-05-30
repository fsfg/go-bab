package forms

import "testing"

func TestErrors(t *testing.T) {
	errors := errors{}

	expected := "invalid"

	errors.Add("email", expected)
	errors.Add("email", "too long")

	msg := errors.Get("email")

	if msg != expected {
		t.Errorf("unexpected error message, expected %s got %s", expected, msg)
	}

	msg = errors.Get("field_that_doesnot_exist")
	if msg != "" {
		t.Error("errors show message for non-existent field")
	}

}
