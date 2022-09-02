package forms

import "strings"

type errors map[string][]string

// Add adds an error message to a given form field
func (err errors) Add(field, message string) {
	err[field] = append(err[field], message)
}

// Get returns the first error message
func (err errors) Get(field string) string {
	es := err[field]
	if len(es) == 0 {
		return ""
	}

	return es[0]
}

// FormatFieldName formats camel-case string to to capitalized space-separated one
func FormatFieldName(fieldName string) string {
	var res []string

	for _, w := range strings.Split(fieldName, "_") {
		res = append(res, strings.Title(w))
	}
	return strings.Join(res[:], " ")
}
