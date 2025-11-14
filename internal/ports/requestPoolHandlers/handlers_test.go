package requestpoolhandlers

import (
	"avito_task/internal/domain"
	mockhandlers "avito_task/internal/ports/requestpoolhandlers/mocks"
	"avito_task/pkg/e"
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"log/slog"

	"github.com/gin-gonic/gin"
	"github.com/golang/mock/gomock"
	"github.com/google/uuid"
)

// небольшой helper для логгера
func newTestLogger() *slog.Logger {
	return slog.New(slog.NewJSONHandler(bytes.NewBuffer(nil), &slog.HandlerOptions{Level: slog.LevelDebug}))
}

// ========== Create ==========

func TestHandler_Create_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := mockhandlers.NewMockPRHandler(ctrl)
	h := NewHandler(newTestLogger(), mockSvc)

	r := gin.New()
	r.POST("/prs", h.Create)

	authorID := uuid.New()

	reqBody := map[string]any{
		"title":     "test PR",
		"author_id": authorID.String(),
	}
	bodyBytes, _ := json.Marshal(reqBody)

	// ожидание на сервис
	mockSvc.
		EXPECT().
		Create(gomock.Any(), gomock.AssignableToTypeOf(domain.PullRequest{})).
		Return(domain.PullRequest{
			ID:       uuid.New(),
			Title:    "test PR",
			AuthorID: authorID,
		}, nil).
		Times(1)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/prs", bytes.NewReader(bodyBytes))
	req.Header.Set("Content-Type", "application/json")

	r.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d, body=%s", w.Code, http.StatusCreated, w.Body.String())
	}
}

func TestHandler_Create_InvalidAuthorID(t *testing.T) {
	gin.SetMode(gin.TestMode)

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := mockhandlers.NewMockPRHandler(ctrl)
	h := NewHandler(newTestLogger(), mockSvc)

	r := gin.New()
	r.POST("/prs", h.Create)

	body := []byte(`{"title":"test","author_id":"not-a-uuid"}`)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/prs", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d, body=%s", w.Code, http.StatusBadRequest, w.Body.String())
	}
}

func TestHandler_Create_NotFoundFromService(t *testing.T) {
	gin.SetMode(gin.TestMode)

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := mockhandlers.NewMockPRHandler(ctrl)
	h := NewHandler(newTestLogger(), mockSvc)

	r := gin.New()
	r.POST("/prs", h.Create)

	authorID := uuid.New()
	reqBody := map[string]any{
		"title":     "test PR",
		"author_id": authorID.String(),
	}
	bodyBytes, _ := json.Marshal(reqBody)

	mockSvc.
		EXPECT().
		Create(gomock.Any(), gomock.AssignableToTypeOf(domain.PullRequest{})).
		Return(domain.PullRequest{}, e.ErrNotFound).
		Times(1)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/prs", bytes.NewReader(bodyBytes))
	req.Header.Set("Content-Type", "application/json")

	r.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d, body=%s", w.Code, http.StatusNotFound, w.Body.String())
	}
}

// ========== Get ==========

func TestHandler_Get_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := mockhandlers.NewMockPRHandler(ctrl)
	h := NewHandler(newTestLogger(), mockSvc)

	r := gin.New()
	r.GET("/prs/:id", h.Get)

	id := uuid.New()
	expected := domain.PullRequest{ID: id, Title: "test"}

	mockSvc.
		EXPECT().
		Get(gomock.Any(), id).
		Return(expected, nil).
		Times(1)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/prs/"+id.String(), nil)

	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d, body=%s", w.Code, http.StatusOK, w.Body.String())
	}
}

func TestHandler_Get_InvalidID(t *testing.T) {
	gin.SetMode(gin.TestMode)

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := mockhandlers.NewMockPRHandler(ctrl)
	h := NewHandler(newTestLogger(), mockSvc)

	r := gin.New()
	r.GET("/prs/:id", h.Get)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/prs/not-uuid", nil)

	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d, body=%s", w.Code, http.StatusBadRequest, w.Body.String())
	}
}

func TestHandler_Get_NotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := mockhandlers.NewMockPRHandler(ctrl)
	h := NewHandler(newTestLogger(), mockSvc)

	r := gin.New()
	r.GET("/prs/:id", h.Get)

	id := uuid.New()

	mockSvc.
		EXPECT().
		Get(gomock.Any(), id).
		Return(domain.PullRequest{}, e.ErrNotFound).
		Times(1)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/prs/"+id.String(), nil)

	r.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d, body=%s", w.Code, http.StatusNotFound, w.Body.String())
	}
}

// ========== Update ==========

func TestHandler_Update_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := mockhandlers.NewMockPRHandler(ctrl)
	h := NewHandler(newTestLogger(), mockSvc)

	r := gin.New()
	r.PUT("/prs/:id", h.Update)

	id := uuid.New()
	title := "updated"
	body := map[string]any{
		"title": title,
	}
	bodyBytes, _ := json.Marshal(body)

	// ожидаем, что сервис получит PullRequest с этим ID и тайтлом
	mockSvc.
		EXPECT().
		Update(gomock.Any(), gomock.AssignableToTypeOf(domain.PullRequest{})).
		DoAndReturn(func(ctx context.Context, pr domain.PullRequest) (domain.PullRequest, error) {
			if pr.ID != id || pr.Title != title {
				t.Fatalf("unexpected PR passed to Update: %+v", pr)
			}
			return pr, nil
		}).
		Times(1)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPut, "/prs/"+id.String(), bytes.NewReader(bodyBytes))
	req.Header.Set("Content-Type", "application/json")

	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d, body=%s", w.Code, http.StatusOK, w.Body.String())
	}
}

func TestHandler_Update_InvalidID(t *testing.T) {
	gin.SetMode(gin.TestMode)

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := mockhandlers.NewMockPRHandler(ctrl)
	h := NewHandler(newTestLogger(), mockSvc)

	r := gin.New()
	r.PUT("/prs/:id", h.Update)

	body := []byte(`{"title":"x"}`)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPut, "/prs/not-uuid", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d, body=%s", w.Code, http.StatusBadRequest, w.Body.String())
	}
}

func TestHandler_Update_NotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := mockhandlers.NewMockPRHandler(ctrl)
	h := NewHandler(newTestLogger(), mockSvc)

	r := gin.New()
	r.PUT("/prs/:id", h.Update)

	id := uuid.New()
	body := []byte(`{"title":"x"}`)

	mockSvc.
		EXPECT().
		Update(gomock.Any(), gomock.AssignableToTypeOf(domain.PullRequest{})).
		Return(domain.PullRequest{}, e.ErrNotFound).
		Times(1)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPut, "/prs/"+id.String(), bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	r.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d, body=%s", w.Code, http.StatusNotFound, w.Body.String())
	}
}

// ========== Merge ==========

func TestHandler_Merge_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := mockhandlers.NewMockPRHandler(ctrl)
	h := NewHandler(newTestLogger(), mockSvc)

	r := gin.New()
	r.POST("/prs/:id/merge", h.Merge)

	id := uuid.New()
	pr := domain.PullRequest{ID: id, Status: "MERGED"}

	mockSvc.
		EXPECT().
		Merge(gomock.Any(), id).
		Return(pr, nil).
		Times(1)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/prs/"+id.String()+"/merge", nil)

	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d, body=%s", w.Code, http.StatusOK, w.Body.String())
	}
}

func TestHandler_Merge_InvalidID(t *testing.T) {
	gin.SetMode(gin.TestMode)

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := mockhandlers.NewMockPRHandler(ctrl)
	h := NewHandler(newTestLogger(), mockSvc)

	r := gin.New()
	r.POST("/prs/:id/merge", h.Merge)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/prs/not-uuid/merge", nil)

	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d, body=%s", w.Code, http.StatusBadRequest, w.Body.String())
	}
}

func TestHandler_Merge_NotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := mockhandlers.NewMockPRHandler(ctrl)
	h := NewHandler(newTestLogger(), mockSvc)

	r := gin.New()
	r.POST("/prs/:id/merge", h.Merge)

	id := uuid.New()

	mockSvc.
		EXPECT().
		Merge(gomock.Any(), id).
		Return(domain.PullRequest{}, e.ErrNotFound).
		Times(1)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/prs/"+id.String()+"/merge", nil)

	r.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d, body=%s", w.Code, http.StatusNotFound, w.Body.String())
	}
}
