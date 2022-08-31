package handlers

import (
    "fmt"
    "gitlab.com/fsfg/bed-and-breakfast/internal/config"
    "gitlab.com/fsfg/bed-and-breakfast/internal/forms"
    "gitlab.com/fsfg/bed-and-breakfast/internal/models"
    "gitlab.com/fsfg/bed-and-breakfast/internal/render"
    "encoding/json"
    "log"
    "net/http"
)

type Repository struct {
    App *config.AppConfig
}

// Repo the repository used by the handlers
var Repo *Repository

// NewRepo creates a new repository
func NewRepo(app *config.AppConfig) (r *Repository) {
    r = &Repository{
        App: app,
    }
    return
}

// NewHandlers sets repository for the handlers
func NewHandlers(repo *Repository) {
    Repo = repo
}

// Home is the handler for the home page
func (r *Repository) Home(w http.ResponseWriter, req *http.Request) {
    remoteAddr := req.RemoteAddr
    r.App.Session.Put(req.Context(), "remote_addr", remoteAddr)

    render.RenderTemplate(w, req, "home.page.tmpl", &models.TemplateData{})
}

// About is the handler for the about page
func (r *Repository) About(w http.ResponseWriter, req *http.Request) {
    stringMap := map[string]string{
        "test": "Hello, again",
    }

    remoteAddr := r.App.Session.GetString(req.Context(), "remote_addr")
    stringMap["remote_addr"] = remoteAddr

    render.RenderTemplate(w, req, "about.page.tmpl", &models.TemplateData{StringMap: stringMap})
}

// Reservation renders the make a reservation page and displays form
func (r *Repository) Reservation(w http.ResponseWriter, req *http.Request) {
    var emptyReservation models.Reservation
    data := make(map[string]interface{})
    data["reservation"] = emptyReservation

    render.RenderTemplate(w, req, "make-reservation.page.tmpl", &models.TemplateData{
        Form: forms.New(nil),
        Data: data,
    })
}

// PostReservation
func (r *Repository) PostReservation(w http.ResponseWriter, req *http.Request) {
    err := req.ParseForm()
    if err != nil {
        log.Println(err)
        return
    }

    reservation := models.Reservation{
        FirstName: req.Form.Get("first_name"),
        LastName: req.Form.Get("last_name"),
        Email: req.Form.Get("email"),
        Phone: req.Form.Get("phone"),
    }

    form := forms.New(req.PostForm)

    form.Required("first_name", "last_name", "email")
    form.MinLength("first_name", 3, req)
    form.IsEmail("email")

    if !form.Valid() {
        data := make(map[string]interface{})
        data["reservation"] = reservation

        render.RenderTemplate(w, req, "make-reservation.page.tmpl", &models.TemplateData{
            Form: form,
            Data: data,
        })
        return
    }

    r.App.Session.Put(req.Context(), "reservation", reservation)
    http.Redirect(w, req, "/reservation-summary", http.StatusSeeOther)
}

// Generals renders the room page
func (r *Repository) Generals(w http.ResponseWriter, req *http.Request) {
    render.RenderTemplate(w, req, "generals.page.tmpl", &models.TemplateData{})
}

// Majors renders the room page
func (r *Repository) Majors(w http.ResponseWriter, req *http.Request) {
    render.RenderTemplate(w, req, "majors.page.tmpl", &models.TemplateData{})
}

// Availability renders the search availability page
func (r *Repository) Availability(w http.ResponseWriter, req *http.Request) {
    render.RenderTemplate(w, req, "search-availability.page.tmpl", &models.TemplateData{})
}

// PostAvailability
func (r *Repository) PostAvailability(w http.ResponseWriter, req *http.Request) {
    start := req.Form.Get("start")
    end := req.Form.Get("end")

    w.Write([]byte(fmt.Sprintf("start %s; end %s", start, end)))
}

type jsonResponse struct {
    OK      bool    `json:"ok"`
    Message string  `json:"message"`
}

// AvailabilityJson
func (r *Repository) AvailabilityJson(w http.ResponseWriter, req *http.Request) {
    resp := jsonResponse{
        OK:      true,
        Message: "Available",
    }

    out, err := json.Marshal(resp)
    if err != nil {
        log.Println(err)
    }

    w.Header().Set("Content-Type", "application/json")
    w.Write(out)
}

// Contact renders the contact page
func (r *Repository) Contact(w http.ResponseWriter, req *http.Request) {
    render.RenderTemplate(w, req, "contact.page.tmpl", &models.TemplateData{})
}

//
func (r *Repository) ReservationSummary(w http.ResponseWriter, req *http.Request) {
    reservation, ok := r.App.Session.Pop(req.Context(), "reservation").(models.Reservation)
    if !ok {
        log.Println("Cannot get item from the Session")
        r.App.Session.Put(req.Context(), "error", "Cannot get reservation from session")
        http.Redirect(w, req, "/", http.StatusTemporaryRedirect)
        return
    }

    // r.App.Session.Remove(req.Context(), "reservation")

    data := make(map[string]interface{})
    data["reservation"] = reservation

    render.RenderTemplate(w, req, "reservation-summary.page.tmpl", &models.TemplateData{
        Data: data,
    })
}
