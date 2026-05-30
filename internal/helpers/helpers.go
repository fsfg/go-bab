// Package helpers
package helpers

import (
	"gitlab.com/fsfg/bed-and-breakfast/internal/config"
)

var app *config.AppConfig

// NewHelpers sets up app config for helpers
func NewHelpers(a *config.AppConfig) {
	app = a
}
