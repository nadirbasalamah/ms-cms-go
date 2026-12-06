package routes

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"common/db/models"
	"common/dtos"
	"content-service/features"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
)

type testContentService struct {
	contents map[uint]models.Content
	nextID   uint
}

var _ features.Service = (*testContentService)(nil)

func newTestContentService() *testContentService {
	return &testContentService{
		contents: make(map[uint]models.Content),
		nextID:   1,
	}
}

func (s *testContentService) Create(_ context.Context, req *dtos.CreateContentRequest) (models.Content, error) {
	content := models.Content{ID: s.nextID, Title: req.Title, Content: req.Content}
	s.contents[content.ID] = content
	s.nextID++
	return content, nil
}

func (s *testContentService) List(_ context.Context) ([]models.Content, error) {
	contents := make([]models.Content, 0, len(s.contents))
	for _, content := range s.contents {
		contents = append(contents, content)
	}
	return contents, nil
}

func (s *testContentService) Get(_ context.Context, id uint) (models.Content, error) {
	content, ok := s.contents[id]
	if !ok {
		return models.Content{}, gorm.ErrRecordNotFound
	}
	return content, nil
}

func (s *testContentService) Update(_ context.Context, id uint, req *dtos.UpdateContentRequest) (models.Content, error) {
	content, ok := s.contents[id]
	if !ok {
		return models.Content{}, gorm.ErrRecordNotFound
	}
	content.Title = req.Title
	content.Content = req.Content
	s.contents[id] = content
	return content, nil
}

func (s *testContentService) Delete(_ context.Context, id uint) error {
	if _, ok := s.contents[id]; !ok {
		return gorm.ErrRecordNotFound
	}
	delete(s.contents, id)
	return nil
}

func TestContentCRUDRoutes(t *testing.T) {
	service := newTestContentService()
	app := NewApp(service)

	createResponse := performRequest(t, app, http.MethodPost, "/contents", `{"title":"Welcome","content":"Hello"}`)
	if createResponse.Code != fiber.StatusCreated {
		t.Fatalf("POST /contents status = %d, want %d: %s", createResponse.Code, fiber.StatusCreated, createResponse.Body)
	}
	if got := createResponse.Header().Get("X-Content-Type-Options"); got != "nosniff" {
		t.Errorf("X-Content-Type-Options = %q, want nosniff", got)
	}
	var created dtos.Response[models.Content]
	if err := json.Unmarshal(createResponse.Body.Bytes(), &created); err != nil {
		t.Fatalf("decode create response: %v", err)
	}
	if created.Data.ID != 1 || created.Data.Title != "Welcome" || created.Data.Content != "Hello" {
		t.Fatalf("created content = %+v", created.Data)
	}

	listResponse := performRequest(t, app, http.MethodGet, "/contents", "")
	if listResponse.Code != fiber.StatusOK {
		t.Fatalf("GET /contents status = %d, want %d: %s", listResponse.Code, fiber.StatusOK, listResponse.Body)
	}
	var listed dtos.Response[[]models.Content]
	if err := json.Unmarshal(listResponse.Body.Bytes(), &listed); err != nil {
		t.Fatalf("decode list response: %v", err)
	}
	if len(listed.Data) != 1 || listed.Data[0].ID != created.Data.ID {
		t.Fatalf("listed content = %+v", listed.Data)
	}

	getResponse := performRequest(t, app, http.MethodGet, "/contents/1", "")
	if getResponse.Code != fiber.StatusOK {
		t.Fatalf("GET /contents/1 status = %d, want %d: %s", getResponse.Code, fiber.StatusOK, getResponse.Body)
	}

	updateResponse := performRequest(t, app, http.MethodPut, "/contents/1", `{"title":"Updated","content":"Updated body"}`)
	if updateResponse.Code != fiber.StatusOK {
		t.Fatalf("PUT /contents/1 status = %d, want %d: %s", updateResponse.Code, fiber.StatusOK, updateResponse.Body)
	}
	var updated dtos.Response[models.Content]
	if err := json.Unmarshal(updateResponse.Body.Bytes(), &updated); err != nil {
		t.Fatalf("decode update response: %v", err)
	}
	if updated.Data.Title != "Updated" || updated.Data.Content != "Updated body" {
		t.Fatalf("updated content = %+v", updated.Data)
	}

	deleteResponse := performRequest(t, app, http.MethodDelete, "/contents/1", "")
	if deleteResponse.Code != fiber.StatusOK {
		t.Fatalf("DELETE /contents/1 status = %d, want %d: %s", deleteResponse.Code, fiber.StatusOK, deleteResponse.Body)
	}

	missingResponse := performRequest(t, app, http.MethodGet, "/contents/1", "")
	if missingResponse.Code != fiber.StatusNotFound {
		t.Fatalf("GET deleted content status = %d, want %d: %s", missingResponse.Code, fiber.StatusNotFound, missingResponse.Body)
	}
}

func TestContentRoutesRejectInvalidRequests(t *testing.T) {
	app := NewApp(newTestContentService())

	for _, test := range []struct {
		name   string
		method string
		path   string
		body   string
		want   int
	}{
		{name: "missing title", method: http.MethodPost, path: "/contents", body: `{"content":"body"}`, want: fiber.StatusUnprocessableEntity},
		{name: "malformed ID", method: http.MethodGet, path: "/contents/not-a-number", want: fiber.StatusBadRequest},
		{name: "missing content", method: http.MethodPut, path: "/contents/1", body: `{"title":"Title"}`, want: fiber.StatusUnprocessableEntity},
	} {
		t.Run(test.name, func(t *testing.T) {
			response := performRequest(t, app, test.method, test.path, test.body)
			if response.Code != test.want {
				t.Fatalf("status = %d, want %d: %s", response.Code, test.want, response.Body)
			}
		})
	}
}

func TestContentRoutesReturnNotFound(t *testing.T) {
	app := NewApp(newTestContentService())

	for _, test := range []struct {
		method string
		path   string
		body   string
	}{
		{method: http.MethodGet, path: "/contents/10"},
		{method: http.MethodPut, path: "/contents/10", body: `{"title":"Title","content":"Body"}`},
		{method: http.MethodDelete, path: "/contents/10"},
	} {
		response := performRequest(t, app, test.method, test.path, test.body)
		if response.Code != fiber.StatusNotFound {
			t.Errorf("%s %s status = %d, want %d: %s", test.method, test.path, response.Code, fiber.StatusNotFound, response.Body)
		}
	}
}

func performRequest(t *testing.T, app *fiber.App, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	request := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		request.Header.Set("Content-Type", "application/json")
	}
	response, err := app.Test(request)
	if err != nil {
		t.Fatalf("perform %s %s: %v", method, path, err)
	}
	defer response.Body.Close()
	recorder := httptest.NewRecorder()
	recorder.Code = response.StatusCode
	for key, values := range response.Header {
		recorder.Header()[key] = append([]string(nil), values...)
	}
	bodyBytes, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatalf("read %s %s response: %v", method, path, err)
	}
	recorder.Body.Write(bodyBytes)
	return recorder
}
