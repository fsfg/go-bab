package handlers

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"testing"

	"github.com/gofrs/uuid/v5"
	"gitlab.com/fsfg/bed-and-breakfast/internal/driver"
	"gitlab.com/fsfg/bed-and-breakfast/internal/helpers"
	"gitlab.com/fsfg/bed-and-breakfast/internal/models"
)

var tests = []struct {
	url                string
	expectedStatusCode int
}{
	{"/", http.StatusOK},
	{"/about", http.StatusOK},
	{"/generals-quarters", http.StatusOK},
	{"/majors-suite", http.StatusOK},
	{"/search-availability", http.StatusOK},
	{"/contact", http.StatusOK},
	// {"mr", "/make-reservation", "GET", []postData{}, http.StatusOK},
	// {"post-search-availability", "/search-availability", "POST", []postData{
	// 	{key: "start", value: "2026-01-01"},
	// 	{key: "end", value: "2026-01-02"},
	// }, http.StatusOK},
	// {"post-search-availability-json", "/search-availability-json", "POST", []postData{
	// 	{key: "start", value: "2026-01-01"},
	// 	{key: "end", value: "2026-01-02"},
	// }, http.StatusOK},
	// {"make-reservation-post", "/make-reservation", "POST", []postData{
	// 	{key: "first_name", value: "aa"},
	// 	{key: "last_name", value: "bbbb"},
	// 	{key: "email", value: "a.b@example.com"},
	// 	{key: "phone", value: "555-555-5555"},
	// }, http.StatusOK},
}

func TestGetHandlersWithNoSession(t *testing.T) {
	routes := getRoutes()
	ts := httptest.NewTLSServer(routes)
	defer ts.Close()

	for _, test := range tests {
		resp, err := ts.Client().Get(ts.URL + test.url)
		if err != nil {
			t.Log(err)
			t.Fatal(err)
		}

		if resp.StatusCode != test.expectedStatusCode {
			t.Errorf("for %s expected %d but got %d", test.url, test.expectedStatusCode, resp.StatusCode)
		}
	}
}

func TestRepository_Reservation(t *testing.T) {
	roomID, err := uuid.NewV4()
	if err != nil {
		log.Fatal("failed to generate UUIDv4")
	}
	reservation := models.Reservation{
		RoomID: roomID,
		Room: models.Room{
			ID:       roomID,
			RoomName: "General's Quaters",
		},
	}

	req, _ := http.NewRequest("GET", "/make-reservation", nil)
	ctx := getCtx(req)
	req = req.WithContext(ctx)

	rr := httptest.NewRecorder()
	session.Put(ctx, "reservation", reservation)

	handler := http.HandlerFunc(Repo.Reservation)
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf(
			"Reservation handler returned wrong response code: expected %d, got %d",
			http.StatusOK,
			rr.Code,
		)
	}

	// test case where reservation is not in session
	req, _ = http.NewRequest("GET", "/make-reservation", nil)
	ctx = getCtx(req)
	req = req.WithContext(ctx)
	rr = httptest.NewRecorder()
	handler.ServeHTTP(rr, req)
	if rr.Code != http.StatusTemporaryRedirect {
		t.Errorf(
			"Reservation handler returned wrong response code: expected %d, got %d",
			http.StatusTemporaryRedirect,
			rr.Code,
		)
	}

	// test case where room isnot found by reservation.RoomID
	req, _ = http.NewRequest("GET", "/make-reservation", nil)
	ctx = getCtx(req)
	req = req.WithContext(ctx)
	rr = httptest.NewRecorder()
	reservation.RoomID = uuid.Nil
	session.Put(ctx, "reservation", reservation)
	handler.ServeHTTP(rr, req)
	if rr.Code != http.StatusTemporaryRedirect {
		t.Errorf(
			"Reservation handler returned wrong response code: expected %d, got %d",
			http.StatusTemporaryRedirect,
			rr.Code,
		)
	}
}

func TestRepository_PostReservation(t *testing.T) {
	startDateRaw := "2050-01-01"
	endDateRaw := "2050-01-02"
	startDate, _ := helpers.ParseDate(startDateRaw)
	endDate, _ := helpers.ParseDate(endDateRaw)

	roomID, err := uuid.NewV4()
	if err != nil {
		log.Fatal("failed to generate UUIDv4")
	}

	postData := url.Values{}
	postData.Add("first_name", "John")
	postData.Add("last_name", "Doe")
	postData.Add("email", "john.doe@example.com")
	postData.Add("phone", "1234567890")
	postData.Add("start_date", startDateRaw)
	postData.Add("end_date", endDateRaw)
	postData.Add("room_id", roomID.String())

	reservation := models.Reservation{
		RoomID:    roomID,
		StartDate: startDate,
		EndDate:   endDate,
	}

	req, _ := http.NewRequest(
		"POST",
		"/make-reservation",
		strings.NewReader(postData.Encode()),
	)
	ctx := getCtx(req)
	req = req.WithContext(ctx)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	session.Put(ctx, "reservation", reservation)

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(Repo.PostReservation)
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusSeeOther {
		t.Errorf(
			"PostReservation handler returned wrong response code: expected %d, got %d",
			http.StatusSeeOther,
			rr.Code,
		)
	}
}

func TestRepository_PostReservation_no_body(t *testing.T) {
	handler := http.HandlerFunc(Repo.PostReservation)

	// test case where there is no form body
	req, _ := http.NewRequest("POST", "/make-reservation", nil)
	req = req.WithContext(getCtx(req))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusTemporaryRedirect {
		t.Errorf(
			"PostReservation handler returned wrong response code for no request body: expected %d, got %d",
			http.StatusTemporaryRedirect,
			rr.Code,
		)
	}
}

func TestRepository_PostReservation_no_reservation(t *testing.T) {
	handler := http.HandlerFunc(Repo.PostReservation)

	// test case where reservation is not in session
	req, _ := http.NewRequest("POST", "/make-reservation", strings.NewReader(""))
	req = req.WithContext(getCtx(req))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusTemporaryRedirect {
		t.Errorf(
			"PostReservation handler returned wrong response code for reservation not found in the session: expected %d, got %d",
			http.StatusTemporaryRedirect,
			rr.Code,
		)
	}
}

func TestRepository_PostReservation_invalid_form(t *testing.T) {
	handler := http.HandlerFunc(Repo.PostReservation)

	// test case where form is not valid
	req, _ := http.NewRequest("POST", "/make-reservation", strings.NewReader("garbage"))
	ctx := getCtx(req)
	req = req.WithContext(ctx)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	session.Put(ctx, "reservation", models.Reservation{})

	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf(
			"PostReservation handler returned wrong response code for invalid form: expected %d, got %d",
			http.StatusBadRequest,
			rr.Code,
		)
	}
}

func TestRepository_PostReservation_failed_insert(t *testing.T) {
	handler := http.HandlerFunc(Repo.PostReservation)

	postData := url.Values{}
	postData.Add("first_name", "John")
	postData.Add("last_name", "Doe")
	postData.Add("email", "john.doe@example.com")
	postData.Add("phone", "1234567890")
	postData.Add("start_date", "2050-01-01")
	postData.Add("end_date", "2050-01-02")
	postData.Add("room_id", uuid.Nil.String())

	req, _ := http.NewRequest(
		"POST",
		"/make-reservation",
		strings.NewReader(postData.Encode()),
	)
	ctx := getCtx(req)
	req = req.WithContext(ctx)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	session.Put(ctx, "reservation", models.Reservation{})

	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusTemporaryRedirect {
		t.Errorf(
			"PostReservation handler returned wrong response code for failed inserting a reservation: expected %d, got %d",
			http.StatusTemporaryRedirect,
			rr.Code,
		)
	}

	// Case where room restriction insert failed
	roomID, err := uuid.NewV4()
	if err != nil {
		log.Fatal("failed to generate UUIDv4")
	}
	postData.Set("room_id", roomID.String())
	restrictionIDString = uuid.Nil.String()

	req, _ = http.NewRequest(
		"POST",
		"/make-reservation",
		strings.NewReader(postData.Encode()),
	)
	ctx = getCtx(req)
	req = req.WithContext(ctx)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	reservation := models.Reservation{RoomID: roomID}
	session.Put(ctx, "reservation", reservation)

	rr = httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusTemporaryRedirect {
		t.Errorf(
			"PostReservation handler returned wrong response code for failed inserting a room restriction: expected %d, got %d",
			http.StatusTemporaryRedirect,
			rr.Code,
		)
	}

}

func TestRepository_AvailabilityJSON(t *testing.T) {
	roomID, err := uuid.NewV4()
	if err != nil {
		log.Fatal("failed to generate UUIDv4")
	}

	postData := url.Values{}
	postData.Add("start_date", "2050-01-01")
	postData.Add("end_date", "2050-01-02")
	postData.Add("room_id", roomID.String())

	req, _ := http.NewRequest(
		"POST",
		"/search-availability-json",
		strings.NewReader(postData.Encode()),
	)
	req = req.WithContext(getCtx(req))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	handler := http.HandlerFunc(Repo.AvailabilityJSON)

	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf(
			"AvailabilityJSON handler returned wrong response code: expected %d, got %d",
			http.StatusOK,
			rr.Code,
		)
	}

	var jr jsonResponse
	err = json.Unmarshal(rr.Body.Bytes(), &jr)
	if err != nil {
		t.Error("failed to parse JSON")
	}

	if !jr.OK {
		t.Errorf("AvailabilityJSON handler returned wrong JSON\n%v", jr)
	}

	// case with no form body
	req, _ = http.NewRequest("POST", "/search-availability-json", nil)
	req = req.WithContext(getCtx(req))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	rr = httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf(
			"AvailabilityJSON handler returned wrong response code for no form body: expected %d, got %d",
			http.StatusBadRequest,
			rr.Code,
		)
	}

	err = json.Unmarshal(rr.Body.Bytes(), &jr)
	if err != nil {
		t.Error("failed to parse JSON")
	}

	if jr.OK {
		t.Errorf("AvailabilityJSON handler returned wrong JSON for no form body\n%v", jr)
	}

	// case no availability
	postData.Set("room_id", uuid.Nil.String())
	req, _ = http.NewRequest(
		"POST",
		"/search-availability-json",
		strings.NewReader(postData.Encode()),
	)
	req = req.WithContext(getCtx(req))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	rr = httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf(
			"AvailabilityJSON handler returned wrong response code for no availability: expected %d, got %d",
			http.StatusOK,
			rr.Code,
		)
	}

	err = json.Unmarshal(rr.Body.Bytes(), &jr)
	if err != nil {
		t.Error("failed to parse JSON")
	}

	if jr.OK {
		t.Errorf("AvailabilityJSON handler returned wrong JSON for no availability\n%v", jr)
	}
}

func TestNewRepo(t *testing.T) {
	var db driver.DB
	testRepo := NewRepo(&app, &db)

	if reflect.TypeOf(testRepo).String() != "*handlers.Repository" {
		t.Errorf("Did not get correct type from NewRepo: got %s, wanted *Repository", reflect.TypeOf(testRepo).String())
	}
}

func getCtx(req *http.Request) context.Context {
	ctx, err := session.Load(req.Context(), req.Header.Get("X-Session"))
	if err != nil {
		log.Println(err)
	}
	return ctx
}
