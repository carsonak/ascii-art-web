package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestAsciiHandler(t *testing.T) {
	testData := []struct {
		name           string
		method         string
		url            string
		formData       url.Values
		expectedStatus int
	}{
		{
			name:           "Valid Request",
			method:         "POST",
			url:            "/ascii-art",
			formData:       url.Values{"text": {"Hello"}, "banner": {"standard"}},
			expectedStatus: http.StatusOK,
		},
		{
			name:           "Page Not Found",
			method:         "POST",
			url:            "/this-path-does-not-exist",
			expectedStatus: http.StatusNotFound, // 404
		},
		{
			name:           "Invalid method",
			method:         "GET",
			url:            "/ascii-art",
			expectedStatus: http.StatusMethodNotAllowed, // 405
		},
		{
			name:           "Missing Form Data",
			method:         "POST",
			url:            "/ascii-art",
			formData:       url.Values{"text": {""}, "banner": {"standard"}},
			expectedStatus: http.StatusBadRequest, // 400
		},
		{
			name:           "Invalid Characters",
			method:         "POST",
			url:            "/ascii-art",
			formData:       url.Values{"text": {"Hello ©"}, "banner": {"standard"}},
			expectedStatus: http.StatusBadRequest, // 400
		},
		{
			name:           "Unknown banner file",
			method:         "POST",
			url:            "/ascii-art",
			formData:       url.Values{"text": {"Hello"}, "banner": {"corrupted-file"}},
			expectedStatus: http.StatusInternalServerError, // 500
		},
	}

	for _, test := range testData {
		t.Run(test.name, func(t *testing.T) {
			var request *http.Request
			var err error

			if test.method != "POST" {
				request, err = http.NewRequest(test.method, test.url, nil)
			} else {
				request, err = http.NewRequest(test.method, test.url, strings.NewReader(test.formData.Encode()))
				request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			}

			if err != nil {
				t.Fatal(err)
			}

			recorder := httptest.NewRecorder()
			asciiHandler(recorder, request)

			if recorder.Code != test.expectedStatus {
				t.Errorf("handler returned wrong status code: got %v wanted %v", recorder.Code, test.expectedStatus)
			}
		})
	}
}

func TestHomeHandler(t *testing.T) {
	t.Run("GET '/' returns 200", func(t *testing.T) {
		request := httptest.NewRequest("GET", "/", nil)
		recorder := httptest.NewRecorder()

		homeHandler(recorder, request)

		if recorder.Code != http.StatusOK {
			t.Errorf("expected status 200, got %d", recorder.Code)
		}
	})

	t.Run("GET '/unknown' returns 404", func(t *testing.T) {
		request := httptest.NewRequest("GET", "/unknown", nil)
		recorder := httptest.NewRecorder()

		homeHandler(recorder, request)

		if recorder.Code != http.StatusNotFound {
			t.Errorf("expected 404 for invalid path, got %d", recorder.Code)
		}
	})
}
