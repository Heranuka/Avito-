package teamhandlers

import (
	"avito_task/internal/domain"
	mockteam "avito_task/internal/ports/teamhandlers/mocks"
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

// helper для тихого логгера
func newTestLogger() *slog.Logger {
	var buf bytes.Buffer
	return slog.New(slog.NewJSONHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug}))
}

// ========== GetTeam ==========

func TestHandler_GetTeam_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	teamSvc := mockteam.NewMockTeamHandler(ctrl)
	userSvc := mockteam.NewMockUserHandler(ctrl)
	h := NewHandler(newTestLogger(), teamSvc, userSvc)

	r := gin.New()
	r.GET("/teams/:id", h.GetTeam)

	id := uuid.New()
	expected := domain.Team{ID: id, Name: "backend"}

	teamSvc.
		EXPECT().
		Get(gomock.Any(), id).
		Return(expected, nil).
		Times(1)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/teams/"+id.String(), nil)

	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d, body=%s", w.Code, http.StatusOK, w.Body.String())
	}
}

func TestHandler_GetTeam_InvalidID(t *testing.T) {
	gin.SetMode(gin.TestMode)

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	teamSvc := mockteam.NewMockTeamHandler(ctrl)
	userSvc := mockteam.NewMockUserHandler(ctrl)
	h := NewHandler(newTestLogger(), teamSvc, userSvc)

	r := gin.New()
	r.GET("/teams/:id", h.GetTeam)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/teams/not-uuid", nil)

	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d, body=%s", w.Code, http.StatusBadRequest, w.Body.String())
	}
}

func TestHandler_GetTeam_NotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	teamSvc := mockteam.NewMockTeamHandler(ctrl)
	userSvc := mockteam.NewMockUserHandler(ctrl)
	h := NewHandler(newTestLogger(), teamSvc, userSvc)

	r := gin.New()
	r.GET("/teams/:id", h.GetTeam)

	id := uuid.New()

	teamSvc.
		EXPECT().
		Get(gomock.Any(), id).
		Return(domain.Team{}, e.ErrNotFound).
		Times(1)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/teams/"+id.String(), nil)

	r.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d, body=%s", w.Code, http.StatusNotFound, w.Body.String())
	}
}

// ========== GetTeamByName ==========

func TestHandler_GetTeamByName_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	teamSvc := mockteam.NewMockTeamHandler(ctrl)
	userSvc := mockteam.NewMockUserHandler(ctrl)
	h := NewHandler(newTestLogger(), teamSvc, userSvc)

	r := gin.New()
	r.GET("/teams/by-name", h.GetTeamByName)

	name := "backend"
	expected := domain.Team{ID: uuid.New(), Name: name}

	teamSvc.
		EXPECT().
		GetByName(gomock.Any(), name).
		Return(expected, nil).
		Times(1)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/teams/by-name?name="+name, nil)

	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d, body=%s", w.Code, http.StatusOK, w.Body.String())
	}
}

func TestHandler_GetTeamByName_MissingName(t *testing.T) {
	gin.SetMode(gin.TestMode)

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	teamSvc := mockteam.NewMockTeamHandler(ctrl)
	userSvc := mockteam.NewMockUserHandler(ctrl)
	h := NewHandler(newTestLogger(), teamSvc, userSvc)

	r := gin.New()
	r.GET("/teams/by-name", h.GetTeamByName)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/teams/by-name", nil)

	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d, body=%s", w.Code, http.StatusBadRequest, w.Body.String())
	}
}

func TestHandler_GetTeamByName_NotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	teamSvc := mockteam.NewMockTeamHandler(ctrl)
	userSvc := mockteam.NewMockUserHandler(ctrl)
	h := NewHandler(newTestLogger(), teamSvc, userSvc)

	r := gin.New()
	r.GET("/teams/by-name", h.GetTeamByName)

	name := "backend"

	teamSvc.
		EXPECT().
		GetByName(gomock.Any(), name).
		Return(domain.Team{}, e.ErrNotFound).
		Times(1)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/teams/by-name?name="+name, nil)

	r.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d, body=%s", w.Code, http.StatusNotFound, w.Body.String())
	}
}

// ========== ListActiveUsersByTeam ==========

func TestHandler_ListActiveUsersByTeam_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	teamSvc := mockteam.NewMockTeamHandler(ctrl)
	userSvc := mockteam.NewMockUserHandler(ctrl)
	h := NewHandler(newTestLogger(), teamSvc, userSvc)

	r := gin.New()
	r.GET("/teams/:id/users/active", h.ListActiveUsersByTeam)

	teamID := uuid.New()
	users := []*domain.User{
		{ID: uuid.New(), TeamID: teamID, IsActive: true},
	}

	userSvc.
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

func TestHandler_ListActiveUsersByTeam_InvalidID(t *testing.T) {
	gin.SetMode(gin.TestMode)

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	teamSvc := mockteam.NewMockTeamHandler(ctrl)
	userSvc := mockteam.NewMockUserHandler(ctrl)
	h := NewHandler(newTestLogger(), teamSvc, userSvc)

	r := gin.New()
	r.GET("/teams/:id/users/active", h.ListActiveUsersByTeam)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/teams/not-uuid/users/active", nil)

	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d, body=%s", w.Code, http.StatusBadRequest, w.Body.String())
	}
}

func TestHandler_ListActiveUsersByTeam_NotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	teamSvc := mockteam.NewMockTeamHandler(ctrl)
	userSvc := mockteam.NewMockUserHandler(ctrl)
	h := NewHandler(newTestLogger(), teamSvc, userSvc)

	r := gin.New()
	r.GET("/teams/:id/users/active", h.ListActiveUsersByTeam)

	teamID := uuid.New()

	userSvc.
		EXPECT().
		ListActiveByTeam(gomock.Any(), teamID).
		Return(nil, e.ErrNotFound).
		Times(1)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/teams/"+teamID.String()+"/users/active", nil)

	r.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d, body=%s", w.Code, http.StatusNotFound, w.Body.String())
	}
}

func TestHandler_ListActiveUsersByTeam_InvalidError(t *testing.T) {
	gin.SetMode(gin.TestMode)

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	teamSvc := mockteam.NewMockTeamHandler(ctrl)
	userSvc := mockteam.NewMockUserHandler(ctrl)
	h := NewHandler(newTestLogger(), teamSvc, userSvc)

	r := gin.New()
	r.GET("/teams/:id/users/active", h.ListActiveUsersByTeam)

	teamID := uuid.New()

	userSvc.
		EXPECT().
		ListActiveByTeam(gomock.Any(), teamID).
		Return(nil, e.ErrInvalid).
		Times(1)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/teams/"+teamID.String()+"/users/active", nil)

	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d, body=%s", w.Code, http.StatusBadRequest, w.Body.String())
	}
}

// ========== CreateTeam ==========

func TestHandler_CreateTeam_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	teamSvc := mockteam.NewMockTeamHandler(ctrl)
	userSvc := mockteam.NewMockUserHandler(ctrl)
	h := NewHandler(newTestLogger(), teamSvc, userSvc)

	r := gin.New()
	r.POST("/teams", h.CreateTeam)

	name := " backend "
	trimmed := "backend"
	created := domain.Team{ID: uuid.New(), Name: trimmed}

	body := map[string]any{"name": name}
	bodyBytes, _ := json.Marshal(body)

	teamSvc.
		EXPECT().
		Create(gomock.Any(), domain.Team{Name: trimmed}).
		Return(created, nil).
		Times(1)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/teams", bytes.NewReader(bodyBytes))
	req.Header.Set("Content-Type", "application/json")

	r.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d, body=%s", w.Code, http.StatusCreated, w.Body.String())
	}
	loc := w.Header().Get("Location")
	if loc == "" {
		t.Fatalf("expected Location header, got empty")
	}
}

func TestHandler_CreateTeam_BadJSON(t *testing.T) {
	gin.SetMode(gin.TestMode)

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	teamSvc := mockteam.NewMockTeamHandler(ctrl)
	userSvc := mockteam.NewMockUserHandler(ctrl)
	h := NewHandler(newTestLogger(), teamSvc, userSvc)

	r := gin.New()
	r.POST("/teams", h.CreateTeam)

	body := []byte(`{"name":123}`)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/teams", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d, body=%s", w.Code, http.StatusBadRequest, w.Body.String())
	}
}

func TestHandler_CreateTeam_EmptyName(t *testing.T) {
	gin.SetMode(gin.TestMode)

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	teamSvc := mockteam.NewMockTeamHandler(ctrl)
	userSvc := mockteam.NewMockUserHandler(ctrl)
	h := NewHandler(newTestLogger(), teamSvc, userSvc)

	r := gin.New()
	r.POST("/teams", h.CreateTeam)

	body := []byte(`{"name":"   "}`)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/teams", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d, body=%s", w.Code, http.StatusBadRequest, w.Body.String())
	}
}

func TestHandler_CreateTeam_InvalidError(t *testing.T) {
	gin.SetMode(gin.TestMode)

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	teamSvc := mockteam.NewMockTeamHandler(ctrl)
	userSvc := mockteam.NewMockUserHandler(ctrl)
	h := NewHandler(newTestLogger(), teamSvc, userSvc)

	r := gin.New()
	r.POST("/teams", h.CreateTeam)

	body := []byte(`{"name":"backend"}`)

	teamSvc.
		EXPECT().
		Create(gomock.Any(), domain.Team{Name: "backend"}).
		Return(domain.Team{}, e.ErrInvalid).
		Times(1)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/teams", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d, body=%s", w.Code, http.StatusBadRequest, w.Body.String())
	}
}

func TestHandler_CreateTeam_Conflict(t *testing.T) {
	gin.SetMode(gin.TestMode)

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	teamSvc := mockteam.NewMockTeamHandler(ctrl)
	userSvc := mockteam.NewMockUserHandler(ctrl)
	h := NewHandler(newTestLogger(), teamSvc, userSvc)

	r := gin.New()
	r.POST("/teams", h.CreateTeam)

	body := []byte(`{"name":"backend"}`)

	teamSvc.
		EXPECT().
		Create(gomock.Any(), domain.Team{Name: "backend"}).
		Return(domain.Team{}, e.ErrConflict).
		Times(1)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/teams", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	r.ServeHTTP(w, req)

	if w.Code != http.StatusConflict {
		t.Fatalf("status = %d, want %d, body=%s", w.Code, http.StatusConflict, w.Body.String())
	}
}
