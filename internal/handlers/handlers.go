// Package handlers
package handlers

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/gofrs/uuid/v5"
	"gitlab.com/fsfg/bed-and-breakfast/internal/config"
	"gitlab.com/fsfg/bed-and-breakfast/internal/driver"
	"gitlab.com/fsfg/bed-and-breakfast/internal/forms"
	"gitlab.com/fsfg/bed-and-breakfast/internal/helpers"
	"gitlab.com/fsfg/bed-and-breakfast/internal/models"
	"gitlab.com/fsfg/bed-and-breakfast/internal/render"
	"gitlab.com/fsfg/bed-and-breakfast/internal/repository"
	"gitlab.com/fsfg/bed-and-breakfast/internal/repository/dbrepo"
)

// 2006-01-02 -- Mon Jan 2 15:04:05 -0700 MST 2006
const layout = "2006-01-02"

// Repository is the repository type
type Repository struct {
	App *config.AppConfig
	DB  repository.DatabaseRepo
}

// Repo is the repository used by handlers
var Repo *Repository

// NewRepo creates a new repository
func NewRepo(a *config.AppConfig, db *driver.DB) *Repository {
	return &Repository{
		App: a,
		DB:  dbrepo.NewPostgresRepo(db.SQL, a),
	}
}

// NewHandlers sets the repository for handlers
func NewHandlers(r *Repository) {
	Repo = r
}

func (m *Repository) Home(w http.ResponseWriter, r *http.Request) {
	remoteIP := r.RemoteAddr
	m.App.Session.Put(r.Context(), "remote_ip", remoteIP)

	render.Template(w, r, "home.page.tmpl", &models.TemplateData{})
}

func (m *Repository) About(w http.ResponseWriter, r *http.Request) {
	stringMap := make(map[string]string)
	stringMap["test"] = "Again"

	remoteIP := m.App.Session.GetString(r.Context(), "remote_ip")
	stringMap["remote_ip"] = remoteIP

	render.Template(w, r, "about.page.tmpl", &models.TemplateData{
		StringMap: stringMap,
	})

}

// Reservation renders the make a reservation page and displays form
func (m *Repository) Reservation(w http.ResponseWriter, r *http.Request) {
	reservation, ok := m.App.Session.Get(r.Context(), "reservation").(models.Reservation)
	if !ok {
		m.App.Session.Put(r.Context(), "error", "Unable to get reservation")
		http.Redirect(w, r, "/", http.StatusTemporaryRedirect)
		return
	}

	room, err := m.DB.GetRoomByID(reservation.RoomID)
	if err != nil {
		m.App.Session.Put(r.Context(), "error", "Unable to find a room")
		http.Redirect(w, r, "/", http.StatusTemporaryRedirect)
		return
	}

	reservation.Room = room

	m.App.Session.Put(r.Context(), "reservation", reservation)

	data := map[string]any{
		"reservation": reservation,
	}

	stringMap := map[string]string{
		"startDate": reservation.StartDate.Format(layout),
		"endDate":   reservation.EndDate.Format(layout),
	}

	render.Template(w, r, "make-reservation.page.tmpl", &models.TemplateData{
		Form:      forms.New(nil),
		Data:      data,
		StringMap: stringMap,
	})
}

var restrictionIDString = "b805a109-2732-4a3f-95a5-92f99b4d6bb8" //TODO:

// PostReservation handles the posting of the reservation form
func (m *Repository) PostReservation(w http.ResponseWriter, r *http.Request) {
	err := r.ParseForm()
	if err != nil {
		m.App.Session.Put(r.Context(), "error", "Failed to parse the form")
		http.Redirect(w, r, "/", http.StatusTemporaryRedirect)
		return
	}

	reservation, ok := m.App.Session.Get(r.Context(), "reservation").(models.Reservation)
	if !ok {
		m.App.Session.Put(r.Context(), "error", "Unable to get reservation")
		http.Redirect(w, r, "/", http.StatusTemporaryRedirect)
		return
	}

	form := forms.New(r.PostForm)

	form.Required(
		"first_name",
		"last_name",
		"email",
		"start_date",
		"end_date",
		"room_id",
	)
	form.MinLength("first_name", 2)
	form.MinLength("last_name", 3)
	form.IsEmail("email")

	reservation.FirstName = r.Form.Get("first_name")
	reservation.LastName = r.Form.Get("last_name")
	reservation.Email = r.Form.Get("email")
	reservation.Phone = r.Form.Get("phone")

	if !form.Valid() {
		data := map[string]any{}
		data["reservation"] = reservation

		w.WriteHeader(http.StatusBadRequest)

		render.Template(w, r, "make-reservation.page.tmpl", &models.TemplateData{
			Form: form,
			Data: data,
		})

		return
	}

	newReservationID, err := m.DB.InsertReservation(reservation)
	if err != nil {
		m.App.ErrorLog.Printf("failed to save a reservation\n%s", err.Error())
		m.App.Session.Put(r.Context(), "error", "Failed to save reservation")
		http.Redirect(w, r, "/", http.StatusTemporaryRedirect)
		return
	}

	reservation.ID = newReservationID

	restrictionID, _ := uuid.FromString(restrictionIDString)
	roomRestriction := models.RoomRestriction{
		StartDate:     reservation.StartDate,
		EndDate:       reservation.EndDate,
		RoomID:        reservation.RoomID,
		ReservationID: newReservationID,
		RestrictionID: restrictionID,
	}

	// TODO: consider transaction
	err = m.DB.InsertRoomRestriction(roomRestriction)
	if err != nil {
		m.App.ErrorLog.Printf(
			"failed to save a room restriction with reservation: %s\n%s",
			roomRestriction.ReservationID,
			err.Error(),
		)
		m.App.Session.Put(r.Context(), "error", "Failed to insert room restriction")
		http.Redirect(w, r, "/", http.StatusTemporaryRedirect)
		return
	}

	// Send notifications
	message := models.MailData{
		From:    "me@here.com",
		To:      reservation.Email,
		Subject: "Reservation Confirmation",
		Content: fmt.Sprintf(
			`
			<strong>Reservation Confirmation</strong><br><br><br>
			Dear %s,<br><br>
			This is to confirm your %s reservation from %s to %s.
			`,
			fmt.Sprintf("%s %s", reservation.FirstName, reservation.LastName),
			reservation.Room.RoomName,
			reservation.StartDate.Format(layout),
			reservation.EndDate.Format(layout),
		),
	}
	m.App.MailChan <- message

	message = models.MailData{
		From:    "me@here.com",
		To:      "me@here.com",
		Subject: "Reservation Notification",
		Content: fmt.Sprintf(
			`
			<strong>Reservation Notification</strong><br><br><br>
			A reservation has been made for %s from %s to %s.
			`,
			reservation.Room.RoomName,
			reservation.StartDate.Format(layout),
			reservation.EndDate.Format(layout),
		),
	}
	m.App.MailChan <- message

	m.App.Session.Put(r.Context(), "reservation", reservation)

	http.Redirect(w, r, "/reservation-summary", http.StatusSeeOther)
}

// Generals renders the room page
func (m *Repository) Generals(w http.ResponseWriter, r *http.Request) {
	render.Template(w, r, "generals.page.tmpl", &models.TemplateData{})
}

// Majors renders the room page
func (m *Repository) Majors(w http.ResponseWriter, r *http.Request) {
	render.Template(w, r, "majors.page.tmpl", &models.TemplateData{})
}

// Availability renders the search availability page
func (m *Repository) Availability(w http.ResponseWriter, r *http.Request) {
	render.Template(w, r, "search-availability.page.tmpl", &models.TemplateData{})
}

func (m *Repository) PostAvailability(w http.ResponseWriter, r *http.Request) {

	start, err := time.Parse(layout, r.Form.Get("start"))
	if err != nil {
		helpers.ServerError(w, err)
		return
	}

	end, err := time.Parse(layout, r.Form.Get("end"))
	if err != nil {
		helpers.ServerError(w, err)
		return
	}

	rooms, err := m.DB.SearchAvailabilityForAllRooms(start, end)
	if err != nil {
		helpers.ServerError(w, err)
		return
	}

	if len(rooms) == 0 {
		m.App.Session.Put(r.Context(), "error", "No Availability")
		http.Redirect(w, r, "/search-availability", http.StatusSeeOther)
		return
	}

	reservation := models.Reservation{
		StartDate: start,
		EndDate:   end,
	}

	m.App.Session.Put(r.Context(), "reservation", reservation)

	render.Template(w, r, "choose-room.page.tmpl", &models.TemplateData{
		Data: map[string]any{"rooms": rooms},
	})
}

func (m *Repository) ChooseRoom(w http.ResponseWriter, r *http.Request) {
	roomID, err := uuid.FromString(chi.URLParam(r, "id"))
	if err != nil {
		helpers.ServerError(w, err)
		return
	}

	reservation, ok := m.App.Session.Get(r.Context(), "reservation").(models.Reservation)
	if !ok {
		m.App.Session.Put(r.Context(), "error", "Cannot get reservation")
		helpers.ServerError(w, errors.New("cannot get reservation"))
		http.Redirect(w, r, "/search-availability", http.StatusTemporaryRedirect)
		return
	}

	reservation.RoomID = roomID

	m.App.Session.Put(r.Context(), "reservation", reservation)

	http.Redirect(w, r, "/make-reservation", http.StatusSeeOther)
}

func (m *Repository) BookRoom(w http.ResponseWriter, r *http.Request) {
	roomID, err := uuid.FromString(r.URL.Query().Get("id"))
	if err != nil {
		helpers.ServerError(w, err)
		return
	}
	startDateRaw := r.URL.Query().Get("s")
	startDate, _ := time.Parse(layout, startDateRaw)
	endDateRaw := r.URL.Query().Get("e")
	endDate, _ := time.Parse(layout, endDateRaw)

	reservation := models.Reservation{
		RoomID:    roomID,
		StartDate: startDate,
		EndDate:   endDate,
	}

	room, err := m.DB.GetRoomByID(roomID)
	if err != nil {
		helpers.ServerError(w, err)
		return
	}

	reservation.Room = room

	m.App.Session.Put(r.Context(), "reservation", reservation)

	http.Redirect(w, r, "/make-reservation", http.StatusSeeOther)
}

type jsonResponse struct {
	OK        bool      `json:"ok"`
	Message   string    `json:"message"`
	RoomID    uuid.UUID `json:"room_id"`
	StartDate string    `json:"start_date"`
	EndDate   string    `json:"end_date"`
}

// AvailabilityJSON handles requests for availability and sends JSON response
func (m *Repository) AvailabilityJSON(w http.ResponseWriter, r *http.Request) {
	err := r.ParseForm()
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		w.Header().Set("Content-Type", "application/json")
		resp := jsonResponse{
			OK:      false,
			Message: "Internal Server Error",
		}
		out, _ := json.Marshal(resp)
		w.Write(out)
		return
	}

	startDateRaw := r.Form.Get("start")
	startDate, _ := time.Parse(layout, startDateRaw)
	endDateRaw := r.Form.Get("end")
	endDate, _ := time.Parse(layout, endDateRaw)
	roomID, _ := uuid.FromString(r.Form.Get("room_id"))

	available, err := m.DB.SearchAvailabilityByDatesByRoomID(startDate, endDate, roomID)
	if err != nil || !available {
		resp := jsonResponse{
			OK:      false,
			Message: "No availability",
		}
		out, _ := json.Marshal(resp)
		w.Header().Set("Content-Type", "application/json")
		w.Write(out)
		return
	}

	resp := jsonResponse{
		OK:        available,
		Message:   "",
		StartDate: startDateRaw,
		EndDate:   endDateRaw,
		RoomID:    roomID,
	}

	out, _ := json.Marshal(resp)
	w.Header().Set("Content-Type", "application/json")
	w.Write(out)
}

// Contact renders the contact page
func (m *Repository) Contact(w http.ResponseWriter, r *http.Request) {
	render.Template(w, r, "contact.page.tmpl", &models.TemplateData{})
}

func (m *Repository) ReservationSummary(w http.ResponseWriter, r *http.Request) {
	// try to get reservation from the session and and typecast it to models.Reservation
	reservation, ok := m.App.Session.Get(r.Context(), "reservation").(models.Reservation)

	if !ok {
		m.App.ErrorLog.Println("Cannot get reservation from session")
		m.App.Session.Put(r.Context(), "error", "Cannot get reservation")
		http.Redirect(w, r, "/make-reservation", http.StatusTemporaryRedirect)
		return
	}

	m.App.Session.Remove(r.Context(), "reservation")

	data := map[string]any{
		"reservation": reservation,
	}

	stringMap := map[string]string{
		"startDate": reservation.StartDate.Format(layout),
		"endDate":   reservation.EndDate.Format(layout),
	}

	render.Template(w, r, "reservation-summary.page.tmpl", &models.TemplateData{
		Data:      data,
		StringMap: stringMap,
	})

}

func (m *Repository) ShowLogin(w http.ResponseWriter, r *http.Request) {
	if helpers.IsAuthenticated(r) {
		http.Redirect(w, r, "/", http.StatusSeeOther)
	}

	render.Template(w, r, "login.page.tmpl", &models.TemplateData{
		Form: forms.New(nil),
	})

}

// PostShowLogin logs in the user
func (m *Repository) PostShowLogin(w http.ResponseWriter, r *http.Request) {
	if err := m.App.Session.RenewToken(r.Context()); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		render.Template(w, r, "login.page.tmpl", &models.TemplateData{
			Form: &forms.Form{},
		})
		return
	}

	if err := r.ParseForm(); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		render.Template(w, r, "login.page.tmpl", &models.TemplateData{
			Form: &forms.Form{},
		})
		return
	}

	form := forms.New(r.PostForm)
	form.Required("email", "password")
	form.IsEmail("email")

	if !form.Valid() {
		w.WriteHeader(http.StatusBadRequest)
		render.Template(w, r, "login.page.tmpl", &models.TemplateData{
			Form: form,
		})
		return
	}

	userID, _, err := m.DB.Authenticate(
		r.Form.Get("email"),
		r.Form.Get("password"),
	)
	if err != nil {
		m.App.Session.Put(r.Context(), "error", "Invalid login credentials")
		http.Redirect(w, r, "/user/login", http.StatusSeeOther)
		return
	}

	m.App.Session.Put(r.Context(), "user_id", userID)
	m.App.Session.Put(r.Context(), "flash", "Logged In Successfully")
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (m *Repository) Logout(w http.ResponseWriter, r *http.Request) {
	_ = m.App.Session.Destroy(r.Context())
	_ = m.App.Session.RenewToken(r.Context())

	m.App.Session.Put(r.Context(), "flash", "Logged Out")

	http.Redirect(w, r, "/user/login", http.StatusSeeOther)
}

func (m *Repository) AdminDashboard(w http.ResponseWriter, r *http.Request) {
	render.Template(w, r, "admin-dashboard.page.tmpl", &models.TemplateData{})
}
