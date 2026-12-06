package handlers

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
)

func TestContentEndpointsProxyCRUD(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Bearer gateway-token" {
			t.Errorf("Authorization header = %q, want forwarded bearer token", got)
		}

		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/contents":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"status":"success","data":[]}`))
		case r.Method == http.MethodGet && r.URL.Path == "/contents/7":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"status":"success","data":{"id":7}}`))
		case r.Method == http.MethodPost && r.URL.Path == "/contents":
			assertContentRequest(t, r, `{"title":"Title","content":"Body"}`)
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"status":"success","data":{"id":7}}`))
		case r.Method == http.MethodPut && r.URL.Path == "/contents/7":
			assertContentRequest(t, r, `{"title":"Updated","content":"Updated body"}`)
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"status":"success","data":{"id":7}}`))
		case r.Method == http.MethodDelete && r.URL.Path == "/contents/7":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"status":"success","message":"content deleted"}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	configureContentService(t, server.URL)

	app := newContentTestApp()
	for _, test := range []struct {
		name       string
		method     string
		path       string
		body       string
		wantStatus int
	}{
		{name: "list", method: http.MethodGet, path: "/contents", wantStatus: http.StatusOK},
		{name: "get", method: http.MethodGet, path: "/contents/7", wantStatus: http.StatusOK},
		{name: "create", method: http.MethodPost, path: "/contents", body: `{"title":"Title","content":"Body"}`, wantStatus: http.StatusCreated},
		{name: "update", method: http.MethodPatch, path: "/contents/7", body: `{"title":"Updated","content":"Updated body"}`, wantStatus: http.StatusOK},
		{name: "delete", method: http.MethodDelete, path: "/contents/7", wantStatus: http.StatusOK},
	} {
		t.Run(test.name, func(t *testing.T) {
			request := httptest.NewRequest(test.method, test.path, strings.NewReader(test.body))
			request.Header.Set("Authorization", "Bearer gateway-token")
			if test.body != "" {
				request.Header.Set("Content-Type", "application/json")
			}
			response, err := app.Test(request)
			if err != nil {
				t.Fatalf("request failed: %v", err)
			}
			defer response.Body.Close()
			if response.StatusCode != test.wantStatus {
				body, _ := io.ReadAll(response.Body)
				t.Fatalf("status = %d, want %d: %s", response.StatusCode, test.wantStatus, body)
			}
		})
	}
}

func TestContentEndpointPreservesUpstreamErrorStatus(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"status":"failed","message":"content not found"}`))
	}))
	defer server.Close()
	configureContentService(t, server.URL)

	app := newContentTestApp()
	response, err := app.Test(httptest.NewRequest(http.MethodGet, "/contents/404", nil))
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", response.StatusCode, http.StatusNotFound)
	}
}

func newContentTestApp() *fiber.App {
	app := fiber.New()
	app.Get("/contents", GetContents)
	app.Get("/contents/:id", GetContent)
	app.Post("/contents", CreateContent)
	app.Patch("/contents/:id", UpdateContent)
	app.Delete("/contents/:id", DeleteContent)
	return app
}

func configureContentService(t *testing.T, baseURL string) {
	t.Helper()
	t.Setenv("APP_MODE", "production")
	t.Setenv("CONTENT_BASE_URL", baseURL)
}

func assertContentRequest(t *testing.T, request *http.Request, want string) {
	t.Helper()
	body, err := io.ReadAll(request.Body)
	if err != nil {
		t.Fatalf("read request body: %v", err)
	}
	var got any
	if err := json.Unmarshal(body, &got); err != nil {
		t.Fatalf("decode request body: %v", err)
	}
	var expected any
	if err := json.Unmarshal([]byte(want), &expected); err != nil {
		t.Fatalf("decode expected body: %v", err)
	}
	gotJSON, _ := json.Marshal(got)
	wantJSON, _ := json.Marshal(expected)
	if string(gotJSON) != string(wantJSON) {
		t.Fatalf("request body = %s, want %s", body, want)
	}
}
