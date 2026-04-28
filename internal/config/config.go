// Package config
package config

import (
	"html/template"
	"log"

	"github.com/alexedwards/scs/v2"
)

type AppConfig struct {
	ErrorLog      *log.Logger
	InfoLog       *log.Logger
	InProduction  bool
	Session       *scs.SessionManager
	TemplateCache map[string]*template.Template
	UseCache      bool
}
