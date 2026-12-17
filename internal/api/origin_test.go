package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
)

// The app has no password on purpose, so whoever is on the network may drive.
// A web page from somewhere else may not: the browser of anyone on the
// network would carry its commands to the app without that person noticing.
const foreignPage = "http://fremde-seite.example"

func TestForeignPagesCannotSendRequests(t *testing.T) {
	srv := httptest.NewServer(newLogoServer(t))
	defer srv.Close()

	for _, c := range []struct{ method, path string }{
		{http.MethodPost, "/api/command"},
		{http.MethodPost, "/api/import"},
		{http.MethodPost, "/api/images"},
		{http.MethodPost, "/api/library/import"},
		{http.MethodPut, "/api/connection"},
		{http.MethodDelete, "/api/library"},
	} {
		for header, value := range map[string]string{
			"Origin":         foreignPage,
			"Sec-Fetch-Site": "cross-site",
		} {
			if code := send(t, c.method, srv.URL+c.path, header, value); code != http.StatusForbidden {
				t.Errorf("%s %s mit %s=%s: %d, erwartet 403", c.method, c.path, header, value, code)
			}
		}
	}
}

func TestTheAppItselfCanSendRequests(t *testing.T) {
	srv := httptest.NewServer(newLogoServer(t))
	defer srv.Close()

	for name, h := range map[string][2]string{
		"eigene Seite":           {"Origin", srv.URL},
		"eigene Seite (Fetch)":   {"Sec-Fetch-Site", "same-origin"},
		"Skript ohne Herkunft":   {"", ""},
		"Adresse selbst getippt": {"Sec-Fetch-Site", "none"},
	} {
		if code := send(t, http.MethodDelete, srv.URL+"/api/library", h[0], h[1]); code != http.StatusOK {
			t.Errorf("%s: %d, erwartet 200", name, code)
		}
	}
}

func TestForeignPagesCannotOpenTheSocket(t *testing.T) {
	srv := httptest.NewServer(newLogoServer(t))
	defer srv.Close()

	conn, res, err := dial(t, srv.URL, foreignPage)
	if err == nil {
		conn.CloseNow()
		t.Fatal("eine fremde Seite konnte sich verbinden")
	}
	if res == nil || res.StatusCode != http.StatusForbidden {
		t.Fatalf("fremde Seite: %v, erwartet 403", err)
	}

	conn, _, err = dial(t, srv.URL, srv.URL)
	if err != nil {
		t.Fatalf("die App selbst kommt nicht durch: %v", err)
	}
	conn.CloseNow()
}

func send(t *testing.T, method, url, header, value string) int {
	t.Helper()
	req, err := http.NewRequest(method, url, strings.NewReader("{}"))
	if err != nil {
		t.Fatal(err)
	}
	if header != "" {
		req.Header.Set(header, value)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	return res.StatusCode
}

func dial(t *testing.T, url, origin string) (*websocket.Conn, *http.Response, error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return websocket.Dial(ctx, strings.Replace(url, "http", "ws", 1)+"/ws?controller=1",
		&websocket.DialOptions{HTTPHeader: http.Header{"Origin": {origin}}})
}
