package userhandlers

import (
	"avito_task/internal/domain"
	mockuser "avito_task/internal/ports/userhandlers/mocks"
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

// helper: тихий логгер
func newTestLogger() *slog.Logger {
	var buf bytes.Buffer
	return slog.New(slog.NewJSONHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug}))
}

// ========== GetUser ==========

func TestHandler_GetUser_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	svc := mockuser.NewMockUserHandler(ctrl)
	h := NewHandler(newTestLogger(), svc)

	r := gin.New()
	r.GET("/users/:id", h.GetUser)

	id := uuid.New()
	expected := domain.User{ID: id, Name: "john"}

	svc.
		EXPECT().
		Get(gomock.Any(), id).
		Return(expected, nil).
		Times(1)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/users/"+id.String(), nil)

	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d, body=%s", w.Code, http.StatusOK, w.Body.String())
	}
}

func TestHandler_GetUser_InvalidID(t *testing.T) {
	gin.SetMode(gin.TestMode)

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	svc := mockuser.NewMockUserHandler(ctrl)
	h := NewHandler(newTestLogger(), svc)

	r := gin.New()
	r.GET("/users/:id", h.GetUser)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/users/not-uuid", nil)

	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d, body=%s", w.Code, http.StatusBadRequest, w.Body.String())
	}
}

func TestHandler_GetUser_InternalError(t *testing.T) {
	gin.SetMode(gin.TestMode)

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	svc := mockuser.NewMockUserHandler(ctrl)
	h := NewHandler(newTestLogger(), svc)

	r := gin.New()
	r.GET("/users/:id", h.GetUser)

	id := uuid.New()

	svc.
		EXPECT().
		Get(gomock.Any(), id).
		Return(domain.User{}, assertError("boom")).
		Times(1)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/users/"+id.String(), nil)

	r.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d, body=%s", w.Code, http.StatusInternalServerError, w.Body.String())
	}
}

// ========== ListActiveUsersByTeam ==========

func TestHandler_ListActiveUsersByTeam_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	svc := mockuser.NewMockUserHandler(ctrl)
	h := NewHandler(newTestLogger(), svc)

	r := gin.New()
	r.GET("/teams/:id/users/active", h.ListActiveUsersByTeam)

	teamID := uuid.New()
	users := []*domain.User{
		{ID: uuid.New(), TeamID: teamID, IsActive: true},
	}

	svc.
		EXPECT().
		ListActiveByTeam(gomock.Any(), teamID).
		Return(users, nil).
		Times(1)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/teams/"+teamID.String()+"/users/active", nil)

	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d, body=%s", w.Code, http.StatusOK, w.Body.String())
	}
}

func TestHandler_ListActiveUsersByTeam_InvalidTeamID(t *testing.T) {
	gin.SetMode(gin.TestMode)

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	svc := mockuser.NewMockUserHandler(ctrl)
	h := NewHandler(newTestLogger(), svc)

	r := gin.New()
	r.GET("/teams/:id/users/active", h.ListActiveUsersByTeam)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/teams/not-uuid/users/active", nil)

	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d, body=%s", w.Code, http.StatusBadRequest, w.Body.String())
	}
}

func TestHandler_ListActiveUsersByTeam_InternalError(t *testing.T) {
	gin.SetMode(gin.TestMode)

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	svc := mockuser.NewMockUserHandler(ctrl)
	h := NewHandler(newTestLogger(), svc)

	r := gin.New()
	r.GET("/teams/:id/users/active", h.ListActiveUsersByTeam)

	teamID := uuid.New()

	svc.
		EXPECT().
		ListActiveByTeam(gomock.Any(), teamID).
		Return(nil, assertError("boom")).
		Times(1)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/teams/"+teamID.String()+"/users/active", nil)

	r.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d, body=%s", w.Code, http.StatusInternalServerError, w.Body.String())
	}
}

// ========== CreateUser ==========

func TestHandler_CreateUser_Success_DefaultActive(t *testing.T) {
	gin.SetMode(gin.TestMode)

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	svc := mockuser.NewMockUserHandler(ctrl)
	h := NewHandler(newTestLogger(), svc)

	r := gin.New()
	r.POST("/users", h.CreateUser)

	teamID := uuid.New()
	reqBody := map[string]any{
		"name":    "john",
		"team_id": teamID.String(),
		// is_active не указали → по умолчанию true
	}
	bodyBytes, _ := json.Marshal(reqBody)

	svc.
		EXPECT().
		Create(gomock.Any(), gomock.AssignableToTypeOf(domain.User{})).
		DoAndReturn(func(_ context.Context, u domain.User) (domain.User, error) {
			if u.Name != "john" || u.TeamID != teamID || !u.IsActive {
				t.Fatalf("unexpected user passed to Create: %+v", u)
			}
			u.ID = uuid.New()
			return u, nil
		}).
		Times(1)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/users", bytes.NewReader(bodyBytes))
	req.Header.Set("Content-Type", "application/json")

	r.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d, body=%s", w.Code, http.StatusCreated, w.Body.String())
	}
	if loc := w.Header().Get("Location"); loc == "" {
		t.Fatalf("expected Location header, got empty")
	}
}

func TestHandler_CreateUser_InvalidTeamID(t *testing.T) {
	gin.SetMode(gin.TestMode)

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	svc := mockuser.NewMockUserHandler(ctrl)
	h := NewHandler(newTestLogger(), svc)

	r := gin.New()
	r.POST("/users", h.CreateUser)

	body := []byte(`{"name":"john","team_id":"not-uuid"}`)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/users", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d, body=%s", w.Code, http.StatusBadRequest, w.Body.String())
	}
}

func TestHandler_CreateUser_BadJSON(t *testing.T) {
	gin.SetMode(gin.TestMode)

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	svc := mockuser.NewMockUserHandler(ctrl)
	h := NewHandler(newTestLogger(), svc)

	r := gin.New()
	r.POST("/users", h.CreateUser)

	body := []byte(`{"name":123,"team_id":"` + uuid.New().String() + `"}`)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/users", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d, body=%s", w.Code, http.StatusBadRequest, w.Body.String())
	}
}

func TestHandler_CreateUser_ServiceError(t *testing.T) {
	gin.SetMode(gin.TestMode)

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	svc := mockuser.NewMockUserHandler(ctrl)
	h := NewHandler(newTestLogger(), svc)

	r := gin.New()
	r.POST("/users", h.CreateUser)

	teamID := uuid.New()
	body := []byte(`{"name":"john","team_id":"` + teamID.String() + `"}`)

	svc.
		EXPECT().
		Create(gomock.Any(), gomock.AssignableToTypeOf(domain.User{})).
		Return(domain.User{}, assertError("invalid")).
		Times(1)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/users", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d, body=%s", w.Code, http.StatusBadRequest, w.Body.String())
	}
}

// helper‑ошибка
type testError string

func (e testError) Error() string { return string(e) }

func assertError(msg string) error { return testError(msg) }
