package config

import (
    "html/template"
    "github.com/alexedwards/scs/v2"
)

type AppConfig struct {
    TemplatesCache map[string]*template.Template
    UseCache bool
    Debug bool
    Session *scs.SessionManager
}
