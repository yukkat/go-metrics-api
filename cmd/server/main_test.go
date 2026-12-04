package main

import (
	"bytes"
	"compress/gzip"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/yukkat/go-metrics-api/internal/helpers"
	"github.com/yukkat/go-metrics-api/internal/repository"
	_ "modernc.org/sqlite"
)

func TestServer(t *testing.T) {
	server := newServer()

	tests := []struct {
		name   string
		path   string
		status int
	}{
		{
			name:   "update",
			path:   "/update/gauge/temperature/25.5",
			status: http.StatusOK,
		},
		{
			name:   "not found",
			path:   "/hello",
			status: http.StatusNotFound,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, test.path, nil)
			res := httptest.NewRecorder()

			server.ServeHTTP(res, req)

			if res.Code != test.status {
				t.Errorf("expected status %d, got %d", test.status, res.Code)
			}
		})
	}
}

func TestServerAcceptsGzip(t *testing.T) {
	server := newServer()

	var compressed bytes.Buffer
	zw := gzip.NewWriter(&compressed)
	if _, err := zw.Write([]byte(`{"id":"temperature","type":"gauge","value":25.5}`)); err != nil {
		t.Fatalf("cannot compress body: %v", err)
	}
	if err := zw.Close(); err != nil {
		t.Fatalf("cannot close gzip writer: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/update", &compressed)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Content-Encoding", "gzip")
	res := httptest.NewRecorder()

	server.ServeHTTP(res, req)

	if res.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, res.Code)
	}

	getReq := httptest.NewRequest(http.MethodGet, "/value/gauge/temperature", nil)
	getRes := httptest.NewRecorder()

	server.ServeHTTP(getRes, getReq)

	if strings.TrimSpace(getRes.Body.String()) != "25.5" {
		t.Errorf("expected value 25.5, got %q", getRes.Body.String())
	}
}

func TestServerUpdates(t *testing.T) {
	body := `[{"id":"temperature","type":"gauge","value":25.5},{"id":"requests","type":"counter","delta":10}]`

	for _, path := range []string{"/updates/", "/updates"} {
		t.Run(path, func(t *testing.T) {
			server := newServer()

			req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			res := httptest.NewRecorder()

			server.ServeHTTP(res, req)

			if res.Code != http.StatusOK {
				t.Fatalf("expected status %d, got %d", http.StatusOK, res.Code)
			}

			getReq := httptest.NewRequest(http.MethodGet, "/value/counter/requests", nil)
			getRes := httptest.NewRecorder()

			server.ServeHTTP(getRes, getReq)

			if strings.TrimSpace(getRes.Body.String()) != "10" {
				t.Errorf("expected value 10, got %q", getRes.Body.String())
			}
		})
	}
}

func TestServerUpdatesAcceptsGzip(t *testing.T) {
	server := newServer()

	var compressed bytes.Buffer
	zw := gzip.NewWriter(&compressed)
	if _, err := zw.Write([]byte(`[{"id":"temperature","type":"gauge","value":25.5}]`)); err != nil {
		t.Fatalf("cannot compress body: %v", err)
	}
	if err := zw.Close(); err != nil {
		t.Fatalf("cannot close gzip writer: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/updates/", &compressed)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Content-Encoding", "gzip")
	res := httptest.NewRecorder()

	server.ServeHTTP(res, req)

	if res.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, res.Code)
	}

	getReq := httptest.NewRequest(http.MethodGet, "/value/gauge/temperature", nil)
	getRes := httptest.NewRecorder()

	server.ServeHTTP(getRes, getReq)

	if strings.TrimSpace(getRes.Body.String()) != "25.5" {
		t.Errorf("expected value 25.5, got %q", getRes.Body.String())
	}
}

func TestServerPing(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("cannot open database: %v", err)
	}
	defer db.Close()

	closedDB, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("cannot open database: %v", err)
	}
	if err := closedDB.Close(); err != nil {
		t.Fatalf("cannot close database: %v", err)
	}

	tests := []struct {
		name   string
		db     *sql.DB
		status int
	}{
		{
			name:   "no database",
			status: http.StatusInternalServerError,
		},
		{
			name:   "database is available",
			db:     db,
			status: http.StatusOK,
		},
		{
			name:   "database is closed",
			db:     closedDB,
			status: http.StatusInternalServerError,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			server := newServerWithStorage(repository.NewMemStorage(), test.db)
			req := httptest.NewRequest(http.MethodGet, "/ping", nil)
			res := httptest.NewRecorder()

			server.ServeHTTP(res, req)

			if res.Code != test.status {
				t.Errorf("expected status %d, got %d", test.status, res.Code)
			}
		})
	}
}

func TestServerSignsResponse(t *testing.T) {
	key := "key"
	server := newServerWithKey(repository.NewMemStorage(), nil, key)

	body := `{"id":"temperature","type":"gauge","value":25.5}`
	req := httptest.NewRequest(http.MethodPost, "/update", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	res := httptest.NewRecorder()

	server.ServeHTTP(res, req)

	if res.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, res.Code)
	}

	want := helpers.HashSHA256(res.Body.Bytes(), key)
	if got := res.Header().Get(helpers.HashSHA256Header); got != want {
		t.Errorf("expected hash %q, got %q", want, got)
	}
}
