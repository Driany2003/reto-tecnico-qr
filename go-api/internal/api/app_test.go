package api

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"reto-tecnico/go-api/internal/matrix"
)

func TestQRCallsStatisticsService(t *testing.T) {
	called := false
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		if r.URL.Path != "/api/statistics" || r.Method != http.MethodPost {
			t.Error("wrong upstream route")
		}
		if r.Header.Get("Content-Type") != "application/json" {
			t.Error("missing JSON content type")
		}
		var body matrix.Result
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
		}
		if len(body.Q) != 2 || len(body.R) != 2 {
			t.Error("missing factorization")
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"max":4,"min":0,"sum":9,"average":1.125,"hasDiagonalMatrix":true,"diagonalMatrices":{"q":true,"r":true}}`))
	}))
	defer server.Close()
	app := NewApp(StatisticsClient{URL: server.URL, HTTP: server.Client()})
	request := httptest.NewRequest(http.MethodPost, "/api/qr", strings.NewReader(`{"matrix":[[3,0],[0,4]]}`))
	request.Header.Set("Content-Type", "application/json")
	response, err := app.Test(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if response.StatusCode != 200 {
		t.Fatalf("status = %d", response.StatusCode)
	}
	var result struct {
		Q, R       [][]float64
		Statistics Statistics
	}
	if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
		t.Fatal(err)
	}
	if !called || len(result.Q) != 2 || len(result.R) != 2 || result.Statistics.Sum != 9 {
		t.Fatal("incomplete response or upstream not called")
	}
}

func TestInvalidRequests(t *testing.T) {
	app := NewApp(StatisticsClient{}) // Una entrada inválida nunca debe llegar al cliente HTTP.
	for _, tc := range []struct {
		name, body, contentType string
		status                  int
	}{
		{"missing", `{}`, "application/json", 400},
		{"empty", `{"matrix":[]}`, "application/json", 400},
		{"ragged", `{"matrix":[[1],[2,3]]}`, "application/json", 400},
		{"null", `{"matrix":[[null]]}`, "application/json", 400},
		{"string", `{"matrix":[["1"]]}`, "application/json", 400},
		{"bool", `{"matrix":[[true]]}`, "application/json", 400},
		{"overflow", `{"matrix":[[1e309]]}`, "application/json", 400},
		{"out of range", `{"matrix":[[1e101]]}`, "application/json", 400},
		{"malformed", `{`, "application/json", 400},
		{"trailing JSON", `{"matrix":[[1]]} {}`, "application/json", 400},
		{"media type", `{}`, "text/plain", 415},
	} {
		t.Run(tc.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodPost, "/api/qr", strings.NewReader(tc.body))
			request.Header.Set("Content-Type", tc.contentType)
			response, err := app.Test(request)
			if err != nil {
				t.Fatal(err)
			}
			defer response.Body.Close()
			if response.StatusCode != tc.status {
				t.Fatalf("got %d, want %d", response.StatusCode, tc.status)
			}
			var body map[string]string
			if err := json.NewDecoder(response.Body).Decode(&body); err != nil || body["error"] == "" {
				t.Fatal("missing JSON error")
			}
		})
	}
}

func TestBodyLimitOverHTTP(t *testing.T) {
	app := NewApp(StatisticsClient{})
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- app.Listener(listener) }()
	t.Cleanup(func() { _ = app.Shutdown(); <-done })
	conn, err := net.DialTimeout("tcp", listener.Addr().String(), time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if err := conn.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
		t.Fatal(err)
	}
	// El servidor rechaza Content-Length antes de leer el cuerpo. Enviar solo
	// las cabeceras evita una carrera entre la escritura y el cierre del socket.
	_, err = fmt.Fprintf(conn, "POST /api/qr HTTP/1.1\r\nHost: localhost\r\nContent-Type: application/json\r\nContent-Length: %d\r\nConnection: close\r\n\r\n", 1024*1024+1)
	if err != nil {
		t.Fatal(err)
	}
	response, err := http.ReadResponse(bufio.NewReader(conn), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if response.StatusCode != 413 {
		t.Fatalf("got %d, want 413", response.StatusCode)
	}
}

func TestUpstreamFailures(t *testing.T) {
	for _, tc := range []struct {
		name    string
		handler http.HandlerFunc
		status  int
	}{
		{"server error", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(500) }, 502},
		{"invalid JSON", func(w http.ResponseWriter, _ *http.Request) { w.Write([]byte(`not json`)) }, 502},
		{"timeout", func(w http.ResponseWriter, _ *http.Request) { time.Sleep(60 * time.Millisecond) }, 504},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(tc.handler)
			defer server.Close()
			client := server.Client()
			client.Timeout = 20 * time.Millisecond
			app := NewApp(StatisticsClient{URL: server.URL, HTTP: client})
			request := httptest.NewRequest(http.MethodPost, "/api/qr", strings.NewReader(`{"matrix":[[1]]}`))
			request.Header.Set("Content-Type", "application/json")
			response, err := app.Test(request)
			if err != nil {
				t.Fatal(err)
			}
			defer response.Body.Close()
			if response.StatusCode != tc.status {
				t.Fatalf("got %d, want %d", response.StatusCode, tc.status)
			}
		})
	}
}
