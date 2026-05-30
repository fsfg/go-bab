package main

import (
	"encoding/gob"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/alexedwards/scs/v2"
	"github.com/gofrs/uuid/v5"
	"gitlab.com/fsfg/bed-and-breakfast/internal/config"
	"gitlab.com/fsfg/bed-and-breakfast/internal/driver"
	"gitlab.com/fsfg/bed-and-breakfast/internal/handlers"
	"gitlab.com/fsfg/bed-and-breakfast/internal/helpers"
	"gitlab.com/fsfg/bed-and-breakfast/internal/models"
	"gitlab.com/fsfg/bed-and-breakfast/internal/render"
)

const portNumber = ":8080"

var app config.AppConfig
var session *scs.SessionManager

func init() {
	gob.Register(models.Reservation{})
	gob.Register(models.Room{})
	gob.Register(models.User{})
	gob.Register(uuid.UUID{})
}

func main() {
	db, err := run()
	if err != nil {
		log.Fatal(err)
	}
	defer db.SQL.Close()

	defer close(app.MailChan)

	log.Println("Starting mail listener...")
	listenForMail()

	fmt.Printf("Starting application on port %s\n", portNumber)

	srv := &http.Server{
		Addr:    portNumber,
		Handler: routes(&app),
	}

	err = srv.ListenAndServe()

	log.Fatal(err)
}

func run() (*driver.DB, error) {

	// Allow to put those into Session
	// Moved to init()

	// Read flags
	inProduction := flag.Bool("production", true, "Application is in production mode")
	useCache := flag.Bool("cache", true, "Use template cache")

	flag.Parse()

	mailChan := make(chan models.MailData)
	app.MailChan = mailChan

	// change this to true when in production
	app.InProduction = *inProduction

	app.InfoLog = log.New(
		os.Stdout,
		"INFO\t",
		log.Ldate|log.Ltime,
	)

	app.ErrorLog = log.New(
		os.Stdout,
		"ERROR\t",
		log.Ldate|log.Ltime|log.Lshortfile,
	)

	session = scs.New()
	session.Lifetime = 24 * time.Hour
	session.Cookie.Persist = true
	session.Cookie.SameSite = http.SameSiteLaxMode
	session.Cookie.Secure = app.InProduction

	app.Session = session

	log.Println("Connecting to database...")
	db, err := driver.ConnectSQL(os.Getenv("DATABASE_URL"))
	if err != nil {
		app.ErrorLog.Println("Cannot connect to database")
		return nil, err
	}
	log.Println("Connected to database")

	tc, err := render.CreateTemplateCache()
	if err != nil {
		app.ErrorLog.Println("Cannot create templates cache")
		return nil, err
	}

	app.TemplateCache = tc
	app.UseCache = *useCache

	repo := handlers.NewRepo(&app, db)
	handlers.NewHandlers(repo)

	render.NewRenderer(&app)

	helpers.NewHelpers(&app)

	return db, nil
}
