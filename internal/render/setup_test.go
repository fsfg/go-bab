package render

import (
	"encoding/gob"
	"github.com/alexedwards/scs/v2"
	"gitlab.com/fsfg/bed-and-breakfast/internal/config"
	"gitlab.com/fsfg/bed-and-breakfast/internal/models"
	"net/http"
	"os"
	"testing"
	"time"
)

var session *scs.SessionManager
var testApp config.AppConfig

func TestMain(m *testing.M) {
	gob.Register(models.Reservation{})

	testApp.Debug = true

	session = scs.New()
	session.Lifetime = 24 * time.Hour
	session.Cookie.Persist = true
	session.Cookie.SameSite = http.SameSiteLaxMode
	session.Cookie.Secure = false

	testApp.Session = session

	app = &testApp

	os.Exit(m.Run())
}

type dumbResponseWriter struct{}

func (tw *dumbResponseWriter) Header() (h http.Header) {
	return
}

func (tw *dumbResponseWriter) WriteHeader(i int) {}

func (tw *dumbResponseWriter) Write(b []byte) (int, error) {
	return len(b), nil
}
