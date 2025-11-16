package teamhandlers_test

import (
	"avito_task/internal/domain"
	teamhandlers "avito_task/internal/ports/teamHandlers"
	mock_teamhandlers "avito_task/internal/ports/teamhandlers/mocks"
	"log/slog"
	"os"

	"avito_task/pkg/e"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/golang/mock/gomock"
)

func setupTeamHandlerTest(t *testing.T) (*teamhandlers.Handler, *mock_teamhandlers.MockTeamHandler, *mock_teamhandlers.MockUserHandler) {
	ctrl := gomock.NewController(t)
	teamMock := mock_teamhandlers.NewMockTeamHandler(ctrl)
	userMock := mock_teamhandlers.NewMockUserHandler(ctrl)
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	h := teamhandlers.NewHandler(logger, teamMock, userMock)
	return h, teamMock, userMock
}

func TestGetTeamByName_Success(t *testing.T) {
	h, teamMock, userMock := setupTeamHandlerTest(t)

	teamName := "devs"
	fakeTeam := domain.Team{
		TeamName: teamName,
		Members:  []domain.TeamMember{},
	}
	fakeUsers := []domain.User{
		{UserId: "u1", Username: "alice", IsActive: true},
		{UserId: "u2", Username: "bob", IsActive: false},
	}

	teamMock.EXPECT().
		GetByName(gomock.Any(), teamName).
		Return(fakeTeam, nil)

	userMock.EXPECT().
		ListActiveByTeam(gomock.Any(), teamName).
		Return(fakeUsers, nil)

	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/team/get?team_name="+teamName, nil)

	h.GetTeamByName(c)

	if w.Code != http.StatusOK {
		t.Fatalf("Expected status %d, got %d", http.StatusOK, w.Code)
	}
	// Можно дополнительно проверить JSON-ответ
}

func TestGetTeamByName_MissingTeamName(t *testing.T) {
	h, _, _ := setupTeamHandlerTest(t)

	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/team/get", nil)

	h.GetTeamByName(c)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("Expected status %d, got %d", http.StatusBadRequest, w.Code)
	}
}

func TestGetTeamByName_ServicesNotFound(t *testing.T) {
	h, teamMock, _ := setupTeamHandlerTest(t)

	teamName := "devs"
	teamMock.EXPECT().
		GetByName(gomock.Any(), teamName).
		Return(domain.Team{}, e.ErrNotFound)

	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/team/get?team_name="+teamName, nil)

	h.GetTeamByName(c)

	if w.Code != http.StatusNotFound {
		t.Fatalf("Expected status %d, got %d", http.StatusNotFound, w.Code)
	}
}

func TestCreateTeam_Success(t *testing.T) {
	h, teamMock, _ := setupTeamHandlerTest(t)

	reqBody := `{
        "team_name": "devs",
        "members": [
            {"user_id": "u1", "username": "alice", "is_active": true}
        ]
    }`

	createdTeam := domain.Team{
		TeamName: "devs",
		Members: []domain.TeamMember{
			{UserId: "u1", Username: "alice", IsActive: true},
		},
	}

	teamMock.EXPECT().
		Create(gomock.Any(), gomock.Any()).
		Return(createdTeam, nil)

	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/team/add", strings.NewReader(reqBody))
	c.Request.Header.Set("Content-Type", "application/json")

	h.CreateTeam(c)

	if w.Code != http.StatusCreated {
		t.Fatalf("Expected status %d, got %d", http.StatusCreated, w.Code)
	}
	// Можно проверить тело ответа json
}

func TestCreateTeam_BadRequest_EmptyTeamName(t *testing.T) {
	h, _, _ := setupTeamHandlerTest(t)

	reqBody := `{
        "team_name": "  ",
        "members": []
    }`

	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/team/add", strings.NewReader(reqBody))
	c.Request.Header.Set("Content-Type", "application/json")

	h.CreateTeam(c)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("Expected status %d, got %d", http.StatusBadRequest, w.Code)
	}
}

func TestCreateTeam_ServiceErrors(t *testing.T) {
	h, teamMock, _ := setupTeamHandlerTest(t)

	reqBody := `{
        "team_name": "devs",
        "members": []
    }`

	cases := []struct {
		err          error
		expectedCode int
	}{
		{e.ErrInvalid, http.StatusBadRequest},
		{e.ErrConflict, http.StatusBadRequest},
		{errors.New("internal error"), http.StatusInternalServerError},
	}

	for _, tc := range cases {
		t.Run(tc.err.Error(), func(t *testing.T) {
			teamMock.EXPECT().
				Create(gomock.Any(), gomock.Any()).
				Return(domain.Team{}, tc.err)

			gin.SetMode(gin.TestMode)
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Request = httptest.NewRequest(http.MethodPost, "/team/add", strings.NewReader(reqBody))
			c.Request.Header.Set("Content-Type", "application/json")

			h.CreateTeam(c)

			if w.Code != tc.expectedCode {
				t.Fatalf("Expected status %d, got %d", tc.expectedCode, w.Code)
			}
		})
	}
}
