// Package config
package config

import (
	"html/template"
	"log"

	"github.com/alexedwards/scs/v2"
	"gitlab.com/fsfg/bed-and-breakfast/internal/models"
)

type AppConfig struct {
	ErrorLog      *log.Logger
	InfoLog       *log.Logger
	InProduction  bool
	MailChan      chan models.MailData
	Session       *scs.SessionManager
	TemplateCache map[string]*template.Template
	UseCache      bool
}
