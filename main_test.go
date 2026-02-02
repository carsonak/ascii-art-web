package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestAsciiHandler(t *testing.T) {
	t.Run("GET /ascii-art returns 405", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/ascii-art", nil)
		rr := httptest.NewRecorder()

		asciiHandler(rr, req)

		if rr.Code != http.StatusMethodNotAllowed {
			t.Errorf("expected 405, got %d", rr.Code)
		}
	})

	t.Run("Valid POST returns 200", func(t *testing.T) {
		// Mocking form data
		formData := url.Values{}
		formData.Set("text", "Hello")
		formData.Set("banner", "standard")

		request := httptest.NewRequest("POST", "/ascii-art", strings.NewReader(formData.Encode()))

		request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		recorder := httptest.NewRecorder()

		asciiHandler(recorder, request)

		if recorder.Code != http.StatusOK {
			t.Errorf("expected status 200, got %v", recorder.Code)
		}
	})
}

func TestHomeHandler(t *testing.T) {
	t.Run("GET / returns 200", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/", nil)
		recorder := httptest.NewRecorder()

		homeHandler(recorder, req)

		if recorder.Code != http.StatusOK {
			t.Errorf("expected status 200, got %d", recorder.Code)
		}
	})

	t.Run("GET /unknown returns 404", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/unknown", nil)
		recorder := httptest.NewRecorder()

		homeHandler(recorder, req)

		if recorder.Code != http.StatusNotFound {
			t.Errorf("expected 404 for invalid path, got %d", recorder.Code)
		}
	})
}
