package userservice_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"avito_task/internal/domain"
	userhandlers "avito_task/internal/ports/userHandlers"
	mock_userhandlers "avito_task/internal/ports/userHandlers/mocks"
	"avito_task/pkg/e"

	"github.com/gin-gonic/gin"
	"github.com/golang/mock/gomock"
	"github.com/google/uuid"
)

func setupRouter(t *testing.T, userSvc *mock_userhandlers.MockUserService, prSvc *mock_userhandlers.MockPRService, statsSvc *mock_userhandlers.MockStatsService) *gin.Engine {
	gin.SetMode(gin.TestMode)
	handler := userhandlers.NewHandler(nil, userSvc, prSvc, statsSvc)

	r := gin.New()
	r.POST("/users/setIsActive", handler.SetIsActive)
	r.GET("/users/getReview", handler.GetUserReviews)
	r.PUT("/users/deactivateTeam", handler.DeactivateTeamUsersAndReassignPRs)
	return r
}

/* ==========================
   --- Тесты для SetIsActive ---
   ========================== */

func TestSetIsActive_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	userSvc := mock_userhandlers.NewMockUserService(ctrl)
	prSvc := mock_userhandlers.NewMockPRService(ctrl)
	statsSvc := mock_userhandlers.NewMockStatsService(ctrl)

	router := setupRouter(t, userSvc, prSvc, statsSvc)

	userID := uuid.New()

	userSvc.EXPECT().
		SetIsActive(gomock.Any(), userID, true).
		Return(domain.User{
			UserId:   userID.String(),
			Username: "testuser",
			TeamName: "teamA",
			IsActive: true,
		}, nil)

	reqBody := map[string]interface{}{
		"user_id":   userID.String(),
		"is_active": true,
	}
	bodyBytes, _ := json.Marshal(reqBody)

	req, _ := http.NewRequest(http.MethodPost, "/users/setIsActive", bytes.NewReader(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", resp.Code)
	}

	var respUser domain.User
	if err := json.Unmarshal(resp.Body.Bytes(), &respUser); err != nil {
		t.Fatal(err)
	}
	if respUser.UserId != userID.String() || respUser.IsActive != true {
		t.Errorf("Unexpected response body: %+v", respUser)
	}
}

func TestSetIsActive_BadJSON(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	userSvc := mock_userhandlers.NewMockUserService(ctrl)
	statsSvc := mock_userhandlers.NewMockStatsService(ctrl)
	prSvc := mock_userhandlers.NewMockPRService(ctrl)

	router := setupRouter(t, userSvc, prSvc, statsSvc)

	req, _ := http.NewRequest(http.MethodPost, "/users/setIsActive", bytes.NewReader([]byte(`{"user_id": "not-a-uuid"}`)))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", resp.Code)
	}
}

func TestSetIsActive_InvalidUUID(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	userSvc := mock_userhandlers.NewMockUserService(ctrl)
	prSvc := mock_userhandlers.NewMockPRService(ctrl)
	statsSvc := mock_userhandlers.NewMockStatsService(ctrl)

	router := setupRouter(t, userSvc, prSvc, statsSvc)

	reqBody := map[string]interface{}{
		"user_id":   "bad-uuid",
		"is_active": true,
	}
	bodyBytes, _ := json.Marshal(reqBody)

	req, _ := http.NewRequest(http.MethodPost, "/users/setIsActive", bytes.NewReader(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", resp.Code)
	}
}

func TestSetIsActive_UserNotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	userSvc := mock_userhandlers.NewMockUserService(ctrl)
	prSvc := mock_userhandlers.NewMockPRService(ctrl)
	statsSvc := mock_userhandlers.NewMockStatsService(ctrl)

	router := setupRouter(t, userSvc, prSvc, statsSvc)

	userID := uuid.New()

	userSvc.EXPECT().
		SetIsActive(gomock.Any(), userID, false).
		Return(domain.User{}, e.ErrNotFound)

	reqBody := map[string]interface{}{
		"user_id":   userID.String(),
		"is_active": false,
	}
	bodyBytes, _ := json.Marshal(reqBody)

	req, _ := http.NewRequest(http.MethodPost, "/users/setIsActive", bytes.NewReader(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusNotFound {
		t.Errorf("Expected status 404, got %d", resp.Code)
	}
}

/* ==========================
   --- Тесты для GetUserReviews ---
   ========================== */

func TestGetUserReviews_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	userSvc := mock_userhandlers.NewMockUserService(ctrl)
	prSvc := mock_userhandlers.NewMockPRService(ctrl)
	statsSvc := mock_userhandlers.NewMockStatsService(ctrl)

	router := setupRouter(t, userSvc, prSvc, statsSvc)

	userID := uuid.New()

	prs := []domain.PullRequestShort{
		{
			AuthorId:        "author1",
			PullRequestId:   "pr1",
			PullRequestName: "PR 1",
			Status:          domain.PullRequestShortStatusOPEN,
		},
	}

	prSvc.EXPECT().
		ListReviewPRs(gomock.Any(), userID).
		Return(prs, nil)

	req, _ := http.NewRequest(http.MethodGet, "/users/getReview?user_id="+userID.String(), nil)
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", resp.Code)
	}

	var respBody struct {
		UserID       string      `json:"user_id"`
		PullRequests interface{} `json:"pull_requests"`
	}
	if err := json.Unmarshal(resp.Body.Bytes(), &respBody); err != nil {
		t.Fatal(err)
	}

	if respBody.UserID != userID.String() || len(respBody.PullRequests.([]interface{})) != 1 {
		t.Errorf("Unexpected response body: %+v", respBody)
	}
}

func TestGetUserReviews_MissingUserID(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	userSvc := mock_userhandlers.NewMockUserService(ctrl)
	prSvc := mock_userhandlers.NewMockPRService(ctrl)
	statsSvc := mock_userhandlers.NewMockStatsService(ctrl)

	router := setupRouter(t, userSvc, prSvc, statsSvc)

	req, _ := http.NewRequest(http.MethodGet, "/users/getReview", nil)
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", resp.Code)
	}
}

func TestGetUserReviews_InvalidUUID(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	userSvc := mock_userhandlers.NewMockUserService(ctrl)
	prSvc := mock_userhandlers.NewMockPRService(ctrl)
	statsSvc := mock_userhandlers.NewMockStatsService(ctrl)

	router := setupRouter(t, userSvc, prSvc, statsSvc)

	req, _ := http.NewRequest(http.MethodGet, "/users/getReview?user_id=bad-uuid", nil)
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", resp.Code)
	}
}

func TestGetUserReviews_ServiceError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	userSvc := mock_userhandlers.NewMockUserService(ctrl)
	prSvc := mock_userhandlers.NewMockPRService(ctrl)
	statsSvc := mock_userhandlers.NewMockStatsService(ctrl)

	router := setupRouter(t, userSvc, prSvc, statsSvc)

	userID := uuid.New()

	prSvc.EXPECT().
		ListReviewPRs(gomock.Any(), userID).
		Return(nil, errors.New("some error"))

	req, _ := http.NewRequest(http.MethodGet, "/users/getReview?user_id="+userID.String(), nil)
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusInternalServerError {
		t.Errorf("Expected status 500, got %d", resp.Code)
	}
}

/* ==========================
   --- Тесты для DeactivateTeamUsersAndReassignPRs ---
   ========================== */

func TestDeactivateTeamUsersAndReassignPRs_MissingTeamName(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	userSvc := mock_userhandlers.NewMockUserService(ctrl)
	prSvc := mock_userhandlers.NewMockPRService(ctrl)
	statsSvc := mock_userhandlers.NewMockStatsService(ctrl)

	router := setupRouter(t, userSvc, prSvc, statsSvc)

	req, _ := http.NewRequest(http.MethodPut, "/users/deactivateTeam", nil)
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", resp.Code)
	}
}

func TestDeactivateTeamUsersAndReassignPRs_ServiceError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	userSvc := mock_userhandlers.NewMockUserService(ctrl)
	prSvc := mock_userhandlers.NewMockPRService(ctrl)
	statsSvc := mock_userhandlers.NewMockStatsService(ctrl)

	router := setupRouter(t, userSvc, prSvc, statsSvc)

	teamName := "teamA"

	userSvc.EXPECT().
		DeactivateTeamUsersAndReassignPRs(gomock.Any(), teamName).
		Return(errors.New("some error"))

	req, _ := http.NewRequest(http.MethodPut, "/users/deactivateTeam?team_name="+teamName, nil)
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusInternalServerError {
		t.Errorf("Expected status 500, got %d", resp.Code)
	}
}
