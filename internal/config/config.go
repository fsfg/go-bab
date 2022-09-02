package config

import (
	"github.com/alexedwards/scs/v2"
	"html/template"
)

// AppConfig holds application configuration
type AppConfig struct {
	TemplatesCache map[string]*template.Template
	UseCache       bool
	Debug          bool
	Session        *scs.SessionManager
}
