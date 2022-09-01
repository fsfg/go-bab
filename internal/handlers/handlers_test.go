package handlers

import (
    "net/http"
    "net/http/httptest"
    "net/url"
    "testing"
)

type postData struct {
    key string
    value string
}

var theTests = []struct {
    url                 string
    method              string
    params              []postData
    expectedStatusCode  int
}{
    {"/", "GET", []postData{}, http.StatusOK},
    {"/about", "GET", []postData{}, http.StatusOK},
    {"/generals-quarters", "GET", []postData{}, http.StatusOK},
    {"/majors-suite", "GET", []postData{}, http.StatusOK},
    {"/search-availability", "GET", []postData{}, http.StatusOK},
    {"/contact", "GET", []postData{}, http.StatusOK},
    {"/make-reservation", "GET", []postData{}, http.StatusOK},
    {"/search-availability", "POST", []postData{
        {key: "start", value: "2022-09-01"},
        {key: "end", value: "2022-09-02"},
    }, http.StatusOK},
    {"/search-availability-json", "POST", []postData{
        {key: "start", value: "2022-09-01"},
        {key: "end", value: "2022-09-02"},
    }, http.StatusOK},
    {"/make-reservation", "POST", []postData{
        {key: "first_name", value: "foo"},
        {key: "last_name", value: "bar"},
        {key: "email", value: "foo@bar.com"},
        {key: "phone", value: "321-654-9870"},
    }, http.StatusOK},
}

func TestHandlers(t *testing.T) {
    routes := getRoutes()
    testServer := httptest.NewTLSServer(routes)
    defer testServer.Close()

    for _, test := range theTests {
        if test.method == "GET" {
            resp, err := testServer.Client().Get(testServer.URL + test.url)
            if err != nil {
                t.Fatal(err)
            }

            if resp.StatusCode != test.expectedStatusCode {
                t.Errorf("for %s expected status is %d but got %d", test.url, test.expectedStatusCode, resp.StatusCode)
            }
        } else {
            values := url.Values{}
            for _, x := range test.params {
                values.Add(x.key, x.value)
            }

            resp, err := testServer.Client().PostForm(testServer.URL + test.url, values)
            if err != nil {
                t.Fatal(err)
            }

            if resp.StatusCode != test.expectedStatusCode {
                t.Errorf("for %s expected status is %d but got %d", test.url, test.expectedStatusCode, resp.StatusCode)
            }
        }
    }
}
