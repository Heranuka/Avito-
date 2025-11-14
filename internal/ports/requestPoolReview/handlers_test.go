package requestpoolreview

import (
	"avito_task/internal/domain"
	mockreview "avito_task/internal/ports/requestpoolreview/mocks"
	"avito_task/pkg/e"
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"log/slog"

	"github.com/gin-gonic/gin"
	"github.com/golang/mock/gomock"
	"github.com/google/uuid"
)

// helper для логгера, чтобы не засорять вывод
func newTestLogger() *slog.Logger {
	var buf bytes.Buffer
	return slog.New(slog.NewJSONHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug}))
}

// ========== ListReviewers ==========

func TestHandler_ListReviewers_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := mockreview.NewMockPRReviewerHandler(ctrl)
	h := NewHandler(newTestLogger(), mockSvc)

	r := gin.New()
	r.GET("/prs/:id/reviewers", h.ListReviewers)

	prID := uuid.New()
	items := []*domain.PRReviewer{
		{ID: uuid.New(), ReviewerID: uuid.New()},
	}

	mockSvc.
		EXPECT().
		ListByPR(gomock.Any(), prID).
		Return(items, nil).
		Times(1)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/prs/"+prID.String()+"/reviewers", nil)

	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d, body=%s", w.Code, http.StatusOK, w.Body.String())
	}
}

func TestHandler_ListReviewers_InvalidID(t *testing.T) {
	gin.SetMode(gin.TestMode)

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := mockreview.NewMockPRReviewerHandler(ctrl)
	h := NewHandler(newTestLogger(), mockSvc)

	r := gin.New()
	r.GET("/prs/:id/reviewers", h.ListReviewers)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/prs/not-uuid/reviewers", nil)

	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d, body=%s", w.Code, http.StatusBadRequest, w.Body.String())
	}
}

func TestHandler_ListReviewers_NotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := mockreview.NewMockPRReviewerHandler(ctrl)
	h := NewHandler(newTestLogger(), mockSvc)

	r := gin.New()
	r.GET("/prs/:id/reviewers", h.ListReviewers)

	prID := uuid.New()

	mockSvc.
		EXPECT().
		ListByPR(gomock.Any(), prID).
		Return(nil, e.ErrNotFound).
		Times(1)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/prs/"+prID.String()+"/reviewers", nil)

	r.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d, body=%s", w.Code, http.StatusNotFound, w.Body.String())
	}
}

// ========== CountReviewers ==========

func TestHandler_CountReviewers_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := mockreview.NewMockPRReviewerHandler(ctrl)
	h := NewHandler(newTestLogger(), mockSvc)

	r := gin.New()
	r.GET("/prs/:id/reviewers/count", h.CountReviewers)

	prID := uuid.New()

	mockSvc.
		EXPECT().
		CountByPR(gomock.Any(), prID).
		Return(2, nil).
		Times(1)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/prs/"+prID.String()+"/reviewers/count", nil)

	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d, body=%s", w.Code, http.StatusOK, w.Body.String())
	}
}

func TestHandler_CountReviewers_InvalidID(t *testing.T) {
	gin.SetMode(gin.TestMode)

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := mockreview.NewMockPRReviewerHandler(ctrl)
	h := NewHandler(newTestLogger(), mockSvc)

	r := gin.New()
	r.GET("/prs/:id/reviewers/count", h.CountReviewers)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/prs/not-uuid/reviewers/count", nil)

	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d, body=%s", w.Code, http.StatusBadRequest, w.Body.String())
	}
}

func TestHandler_CountReviewers_NotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := mockreview.NewMockPRReviewerHandler(ctrl)
	h := NewHandler(newTestLogger(), mockSvc)

	r := gin.New()
	r.GET("/prs/:id/reviewers/count", h.CountReviewers)

	prID := uuid.New()

	mockSvc.
		EXPECT().
		CountByPR(gomock.Any(), prID).
		Return(0, e.ErrNotFound).
		Times(1)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/prs/"+prID.String()+"/reviewers/count", nil)

	r.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d, body=%s", w.Code, http.StatusNotFound, w.Body.String())
	}
}

// ========== AddReviewer ==========

func TestHandler_AddReviewer_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := mockreview.NewMockPRReviewerHandler(ctrl)
	h := NewHandler(newTestLogger(), mockSvc)

	r := gin.New()
	r.POST("/prs/:id/reviewers", h.AddReviewer)

	prID := uuid.New()
	reviewerID := uuid.New()

	body := map[string]any{
		"reviewer_id": reviewerID.String(),
	}
	bodyBytes, _ := json.Marshal(body)

	mockSvc.
		EXPECT().
		Add(gomock.Any(), prID, reviewerID).
		Return(nil).
		Times(1)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/prs/"+prID.String()+"/reviewers", bytes.NewReader(bodyBytes))
	req.Header.Set("Content-Type", "application/json")

	r.ServeHTTP(w, req)

	if w.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d, body=%s", w.Code, http.StatusNoContent, w.Body.String())
	}
}

func TestHandler_AddReviewer_InvalidPRID(t *testing.T) {
	gin.SetMode(gin.TestMode)

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := mockreview.NewMockPRReviewerHandler(ctrl)
	h := NewHandler(newTestLogger(), mockSvc)

	r := gin.New()
	r.POST("/prs/:id/reviewers", h.AddReviewer)

	body := []byte(`{"reviewer_id":"` + uuid.New().String() + `"}`)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/prs/not-uuid/reviewers", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d, body=%s", w.Code, http.StatusBadRequest, w.Body.String())
	}
}

func TestHandler_AddReviewer_BadJSON(t *testing.T) {
	gin.SetMode(gin.TestMode)

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := mockreview.NewMockPRReviewerHandler(ctrl)
	h := NewHandler(newTestLogger(), mockSvc)

	r := gin.New()
	r.POST("/prs/:id/reviewers", h.AddReviewer)

	prID := uuid.New()
	body := []byte(`{"reviewer_id":123}`) // неправильный тип

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/prs/"+prID.String()+"/reviewers", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d, body=%s", w.Code, http.StatusBadRequest, w.Body.String())
	}
}

func TestHandler_AddReviewer_InvalidReviewerID(t *testing.T) {
	gin.SetMode(gin.TestMode)

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := mockreview.NewMockPRReviewerHandler(ctrl)
	h := NewHandler(newTestLogger(), mockSvc)

	r := gin.New()
	r.POST("/prs/:id/reviewers", h.AddReviewer)

	prID := uuid.New()
	body := []byte(`{"reviewer_id":"not-uuid"}`)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/prs/"+prID.String()+"/reviewers", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d, body=%s", w.Code, http.StatusBadRequest, w.Body.String())
	}
}

func TestHandler_AddReviewer_NotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := mockreview.NewMockPRReviewerHandler(ctrl)
	h := NewHandler(newTestLogger(), mockSvc)

	r := gin.New()
	r.POST("/prs/:id/reviewers", h.AddReviewer)

	prID := uuid.New()
	reviewerID := uuid.New()

	body := map[string]any{
		"reviewer_id": reviewerID.String(),
	}
	bodyBytes, _ := json.Marshal(body)

	mockSvc.
		EXPECT().
		Add(gomock.Any(), prID, reviewerID).
		Return(e.ErrNotFound).
		Times(1)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/prs/"+prID.String()+"/reviewers", bytes.NewReader(bodyBytes))
	req.Header.Set("Content-Type", "application/json")

	r.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d, body=%s", w.Code, http.StatusNotFound, w.Body.String())
	}
}

// ========== RemoveReviewer ==========

func TestHandler_RemoveReviewer_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := mockreview.NewMockPRReviewerHandler(ctrl)
	h := NewHandler(newTestLogger(), mockSvc)

	r := gin.New()
	r.DELETE("/prs/:id/reviewers/:reviewer_id", h.RemoveReviewer)

	prID := uuid.New()
	reviewerID := uuid.New()

	mockSvc.
		EXPECT().
		Remove(gomock.Any(), prID, reviewerID).
		Return(nil).
		Times(1)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodDelete, "/prs/"+prID.String()+"/reviewers/"+reviewerID.String(), nil)

	r.ServeHTTP(w, req)

	if w.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d, body=%s", w.Code, http.StatusNoContent, w.Body.String())
	}
}

func TestHandler_RemoveReviewer_InvalidPRID(t *testing.T) {
	gin.SetMode(gin.TestMode)

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := mockreview.NewMockPRReviewerHandler(ctrl)
	h := NewHandler(newTestLogger(), mockSvc)

	r := gin.New()
	r.DELETE("/prs/:id/reviewers/:reviewer_id", h.RemoveReviewer)

	reviewerID := uuid.New()

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodDelete, "/prs/not-uuid/reviewers/"+reviewerID.String(), nil)

	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d, body=%s", w.Code, http.StatusBadRequest, w.Body.String())
	}
}

func TestHandler_RemoveReviewer_InvalidReviewerID(t *testing.T) {
	gin.SetMode(gin.TestMode)

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := mockreview.NewMockPRReviewerHandler(ctrl)
	h := NewHandler(newTestLogger(), mockSvc)

	r := gin.New()
	r.DELETE("/prs/:id/reviewers/:reviewer_id", h.RemoveReviewer)

	prID := uuid.New()

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodDelete, "/prs/"+prID.String()+"/reviewers/not-uuid", nil)

	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d, body=%s", w.Code, http.StatusBadRequest, w.Body.String())
	}
}

func TestHandler_RemoveReviewer_NotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := mockreview.NewMockPRReviewerHandler(ctrl)
	h := NewHandler(newTestLogger(), mockSvc)

	r := gin.New()
	r.DELETE("/prs/:id/reviewers/:reviewer_id", h.RemoveReviewer)

	prID := uuid.New()
	reviewerID := uuid.New()

	mockSvc.
		EXPECT().
		Remove(gomock.Any(), prID, reviewerID).
		Return(e.ErrNotFound).
		Times(1)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodDelete, "/prs/"+prID.String()+"/reviewers/"+reviewerID.String(), nil)

	r.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d, body=%s", w.Code, http.StatusNotFound, w.Body.String())
	}
}
