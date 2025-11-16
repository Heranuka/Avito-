package userhandlers_test

import (
	"avito_task/internal/domain"
	userhandlers "avito_task/internal/ports/userHandlers"
	mock_userhandlers "avito_task/internal/ports/userHandlers/mocks"
	"log/slog"
	"os"

	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/golang/mock/gomock"
	"github.com/google/uuid"
)

func setupUserHandlerTest(t *testing.T) (*userhandlers.Handler, *mock_userhandlers.MockUserService, *mock_userhandlers.MockPRService, *mock_userhandlers.MockStatsService) {
	ctrl := gomock.NewController(t)
	userMock := mock_userhandlers.NewMockUserService(ctrl)
	prMock := mock_userhandlers.NewMockPRService(ctrl)
	statsMock := mock_userhandlers.NewMockStatsService(ctrl)

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil)) // Инициализация реального логера

	h := userhandlers.NewHandler(logger, userMock, prMock, statsMock)
	return h, userMock, prMock, statsMock
}

func TestSetIsActive_Success(t *testing.T) {
	h, userMock, _, _ := setupUserHandlerTest(t)

	userID := uuid.New()
	reqBody := `{"user_id":"` + userID.String() + `","is_active":true}`

	returnedUser := domain.User{
		UserId:   userID.String(),
		Username: "Alice",
		TeamName: "devs",
		IsActive: true,
	}

	userMock.EXPECT().
		SetIsActive(gomock.Any(), userID, true).
		Return(returnedUser, nil)

	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/users/setIsActive", strings.NewReader(reqBody))
	c.Request.Header.Set("Content-Type", "application/json")

	h.SetIsActive(c)

	if w.Code != http.StatusOK {
		t.Fatalf("Expected status %d, got %d", http.StatusOK, w.Code)
	}
}

func TestSetIsActive_BadRequest_InvalidUUID(t *testing.T) {
	h, _, _, _ := setupUserHandlerTest(t)
	reqBody := `{"user_id":"invalid-uuid","is_active":true}`

	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/users/setIsActive", strings.NewReader(reqBody))
	c.Request.Header.Set("Content-Type", "application/json")

	h.SetIsActive(c)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("Expected %d got %d", http.StatusBadRequest, w.Code)
	}
}

func TestGetUserReviews_Success(t *testing.T) {
	h, _, prMock, _ := setupUserHandlerTest(t)

	userID := uuid.New()
	prs := []domain.PullRequestShort{
		{PullRequestId: "pr1", PullRequestName: "PR One", AuthorId: "author1", Status: domain.PullRequestShortStatusOPEN},
	}

	prMock.EXPECT().
		ListReviewPRs(gomock.Any(), userID).
		Return(prs, nil)

	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/users/getReview?user_id="+userID.String(), nil)

	h.GetUserReviews(c)

	if w.Code != http.StatusOK {
		t.Fatalf("Expected %d got %d", http.StatusOK, w.Code)
	}
}

func TestGetUserReviews_BadRequest_MissingUserID(t *testing.T) {
	h, _, _, _ := setupUserHandlerTest(t)

	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/users/getReview", nil)

	h.GetUserReviews(c)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("Expected %d got %d", http.StatusBadRequest, w.Code)
	}
}

func TestGetReviewAssignmentsStats_Success(t *testing.T) {
	h, _, _, statsMock := setupUserHandlerTest(t)

	stats := []domain.ReviewAssignmentStats{
		{UserID: "u1", AssignCount: 10},
	}

	statsMock.EXPECT().
		GetReviewAssignmentsCountByUser(gomock.Any()).
		Return(stats, nil)

	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/stats/reviewAssignments", nil)

	h.GetReviewAssignmentsStats(c)

	if w.Code != http.StatusOK {
		t.Fatalf("Expected %d got %d", http.StatusOK, w.Code)
	}
}

func TestDeactivateTeamUsersAndReassignPRs_Success(t *testing.T) {
	h, userMock, _, _ := setupUserHandlerTest(t)

	teamName := "devs"

	userMock.EXPECT().
		DeactivateTeamUsersAndReassignPRs(gomock.Any(), teamName).
		Return(nil)

	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/users/deactivateTeamUsers?team_name="+teamName, nil)

	h.DeactivateTeamUsersAndReassignPRs(c)

	if w.Code != http.StatusNoContent {
		t.Fatalf("Expected %d got %d, body: %q", http.StatusNoContent, w.Code, w.Body.String())
	}
	if w.Body.Len() != 0 {
		t.Fatalf("Expected empty body for 204 but got %q", w.Body.String())
	}

}

func TestDeactivateTeamUsersAndReassignPRs_BadRequest_MissingTeamName(t *testing.T) {
	h, _, _, _ := setupUserHandlerTest(t)

	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/users/deactivateTeamUsers", nil)

	h.DeactivateTeamUsersAndReassignPRs(c)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("Expected %d got %d", http.StatusBadRequest, w.Code)
	}
}

func TestDeactivateTeamUsersAndReassignPRs_InternalError(t *testing.T) {
	h, userMock, _, _ := setupUserHandlerTest(t)

	teamName := "devs"

	userMock.EXPECT().
		DeactivateTeamUsersAndReassignPRs(gomock.Any(), teamName).
		Return(errors.New("internal error"))

	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/users/deactivateTeamUsers?team_name="+teamName, nil)

	h.DeactivateTeamUsersAndReassignPRs(c)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("Expected %d got %d", http.StatusInternalServerError, w.Code)
	}
}
