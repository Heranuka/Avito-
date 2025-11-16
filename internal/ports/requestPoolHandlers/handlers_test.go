package requestpoolhandlers_test

import (
	"avito_task/internal/domain"
	requestpoolhandlers "avito_task/internal/ports/requestPoolHandlers"
	mock_requestpoolhandlers "avito_task/internal/ports/requestpoolhandlers/mocks"

	"avito_task/pkg/e"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang/mock/gomock"
	"github.com/google/uuid"
)

func setupTest(t *testing.T) (*requestpoolhandlers.Handler, *mock_requestpoolhandlers.MockPRHandler, *slog.Logger) {
	ctrl := gomock.NewController(t)
	mockPRHandler := mock_requestpoolhandlers.NewMockPRHandler(ctrl)
	logger := slog.New(slog.NewTextHandler(new(testWriter), nil))
	handler := requestpoolhandlers.NewHandler(logger, mockPRHandler)
	return handler, mockPRHandler, logger
}

type testWriter struct{}

func (w *testWriter) Write(p []byte) (n int, err error) {
	return len(p), nil
}

func TestHandler_Create_Success(t *testing.T) {
	h, mockPR, _ := setupTest(t)

	prID := uuid.New()
	authorID := uuid.New()

	reqBody := domain.PostPullRequestCreateJSONRequestBody{
		PullRequestId:   prID.String(),
		AuthorId:        authorID.String(),
		PullRequestName: "test pr",
	}
	reqJSON, _ := json.Marshal(reqBody)

	expectedPR := domain.PullRequest{
		PullRequestId:     prID.String(),
		PullRequestName:   "test pr",
		AuthorId:          authorID.String(),
		AssignedReviewers: []string{},
		Status:            domain.PullRequestStatusOPEN,
		CreatedAt:         ptrTime(time.Now()),
	}

	mockPR.EXPECT().
		Create(gomock.Any(), gomock.AssignableToTypeOf(domain.PullRequest{})).
		Return(expectedPR, nil)

	// Setup Gin context
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/pullRequest/create", strings.NewReader(string(reqJSON)))
	c.Request.Header.Set("Content-Type", "application/json")

	h.Create(c)

	if w.Code != http.StatusCreated {
		t.Fatalf("Expected status %d, got %d", http.StatusCreated, w.Code)
	}

	var resp domain.PullRequest
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatal("Failed to decode response body:", err)
	}
	if resp.PullRequestId != expectedPR.PullRequestId {
		t.Errorf("Expected prID %s, got %s", expectedPR.PullRequestId, resp.PullRequestId)
	}
}

func TestHandler_Create_BadRequest_InvalidJSON(t *testing.T) {
	h, _, _ := setupTest(t)

	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/pullRequest/create", strings.NewReader(`{invalid json}`))
	c.Request.Header.Set("Content-Type", "application/json")

	h.Create(c)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("Expected status %d, got %d", http.StatusBadRequest, w.Code)
	}
}

func TestHandler_Create_BadRequest_InvalidUUID(t *testing.T) {
	h, _, _ := setupTest(t)
	// Incorrect pull_request_id
	reqJSON := `{
        "pull_request_id": "not-a-uuid",
        "author_id": "6fdd3bf7-e583-4f38-b9e5-2a5df566d2cf",
        "pull_request_name": "test"
    }`

	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/pullRequest/create", strings.NewReader(reqJSON))
	c.Request.Header.Set("Content-Type", "application/json")

	h.Create(c)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("Expected status %d, got %d", http.StatusBadRequest, w.Code)
	}
}

func TestHandler_Create_ServiceErrors(t *testing.T) {
	h, mockPR, _ := setupTest(t)

	prID := uuid.New()
	authorID := uuid.New()

	cases := []struct {
		err          error
		expectedCode int
		expectedMsg  string
	}{
		{e.ErrInvalid, http.StatusBadRequest, "PR_EXISTS"},
		{e.ErrNotFound, http.StatusNotFound, "NOT_FOUND"},
		{e.ErrConflict, http.StatusConflict, "PR_EXISTS"},
		{errors.New("some internal error"), http.StatusInternalServerError, "PR_EXISTS"},
	}

	for _, tc := range cases {
		t.Run(tc.err.Error(), func(t *testing.T) {
			reqBody := domain.PostPullRequestCreateJSONRequestBody{
				PullRequestId:   prID.String(),
				AuthorId:        authorID.String(),
				PullRequestName: "test pr",
			}
			reqJSON, _ := json.Marshal(reqBody)

			mockPR.EXPECT().
				Create(gomock.Any(), gomock.AssignableToTypeOf(domain.PullRequest{})).
				Return(domain.PullRequest{}, tc.err)

			gin.SetMode(gin.TestMode)
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Request = httptest.NewRequest(http.MethodPost, "/pullRequest/create", strings.NewReader(string(reqJSON)))
			c.Request.Header.Set("Content-Type", "application/json")

			h.Create(c)

			if w.Code != tc.expectedCode {
				t.Fatalf("Expected status %d, got %d", tc.expectedCode, w.Code)
			}
		})
	}
}

func TestHandler_Merge_Success(t *testing.T) {
	h, mockPR, _ := setupTest(t)

	prID := uuid.New()

	reqBody := domain.PostPullRequestMergeJSONRequestBody{
		PullRequestId: prID.String(),
	}
	reqJSON, _ := json.Marshal(reqBody)

	expectedPR := domain.PullRequest{
		PullRequestId: prID.String(),
		Status:        domain.PullRequestStatusMERGED,
		MergedAt:      ptrTime(time.Now()),
	}

	mockPR.EXPECT().
		Merge(gomock.Any(), prID).
		Return(expectedPR, nil)

	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/pullRequest/merge", strings.NewReader(string(reqJSON)))
	c.Request.Header.Set("Content-Type", "application/json")

	h.Merge(c)

	if w.Code != http.StatusOK {
		t.Fatalf("Expected status %d, got %d", http.StatusOK, w.Code)
	}

	var resp domain.PullRequest
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatal("Failed to decode response body:", err)
	}
	if resp.PullRequestId != expectedPR.PullRequestId {
		t.Errorf("Expected prID %s, got %s", expectedPR.PullRequestId, resp.PullRequestId)
	}
	if resp.Status != domain.PullRequestStatusMERGED {
		t.Errorf("Expected status MERGED, got %s", resp.Status)
	}
}

func TestHandler_Merge_BadRequest_InvalidUUID(t *testing.T) {
	h, _, _ := setupTest(t)

	reqJSON := `{"pull_request_id": "not-a-uuid"}`

	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/pullRequest/merge", strings.NewReader(reqJSON))
	c.Request.Header.Set("Content-Type", "application/json")

	h.Merge(c)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("Expected status %d, got %d", http.StatusBadRequest, w.Code)
	}
}

func TestHandler_Merge_ServiceErrors(t *testing.T) {
	h, mockPR, _ := setupTest(t)

	prID := uuid.New()

	cases := []struct {
		err          error
		expectedCode int
		expectedMsg  string
	}{
		{e.ErrInvalid, http.StatusBadRequest, "PR_MERGED"},
		{e.ErrNotFound, http.StatusNotFound, "NOT_FOUND"},
		{e.ErrConflict, http.StatusConflict, "PR_MERGED"},
		{errors.New("some internal error"), http.StatusInternalServerError, "PR_MERGED"},
	}

	for _, tc := range cases {
		t.Run(tc.err.Error(), func(t *testing.T) {
			reqBody := domain.PostPullRequestMergeJSONRequestBody{
				PullRequestId: prID.String(),
			}
			reqJSON, _ := json.Marshal(reqBody)

			mockPR.EXPECT().
				Merge(gomock.Any(), prID).
				Return(domain.PullRequest{}, tc.err)

			gin.SetMode(gin.TestMode)
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Request = httptest.NewRequest(http.MethodPost, "/pullRequest/merge", strings.NewReader(string(reqJSON)))
			c.Request.Header.Set("Content-Type", "application/json")

			h.Merge(c)

			if w.Code != tc.expectedCode {
				t.Fatalf("Expected status %d, got %d", tc.expectedCode, w.Code)
			}
		})
	}
}

func TestHandler_GetWithReviewers_Success(t *testing.T) {
	h, mockPR, _ := setupTest(t)
	prID := uuid.New()

	expectedPR := domain.PullRequest{
		PullRequestId:     prID.String(),
		Status:            domain.PullRequestStatusOPEN,
		AssignedReviewers: []string{"user1", "user2"},
	}

	mockPR.EXPECT().
		GetPullRequestWithReviewers(gomock.Any(), prID).
		Return(expectedPR, nil)

	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/pullRequest/get?pull_request_id="+prID.String(), nil)

	h.GetWithReviewers(c)

	if w.Code != http.StatusOK {
		t.Fatalf("Expected status %d, got %d", http.StatusOK, w.Code)
	}

	var resp domain.PullRequest
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatal("Failed to decode response body:", err)
	}
	if resp.PullRequestId != expectedPR.PullRequestId {
		t.Errorf("Expected prID %s, got %s", expectedPR.PullRequestId, resp.PullRequestId)
	}
}

func TestHandler_GetWithReviewers_BadRequest_MissingParam(t *testing.T) {
	h, _, _ := setupTest(t)

	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/pullRequest/get", nil)

	h.GetWithReviewers(c)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("Expected status %d, got %d", http.StatusBadRequest, w.Code)
	}
}

func TestHandler_GetWithReviewers_BadRequest_InvalidUUID(t *testing.T) {
	h, _, _ := setupTest(t)

	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/pullRequest/get?pull_request_id=invalid-uuid", nil)

	h.GetWithReviewers(c)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("Expected status %d, got %d", http.StatusBadRequest, w.Code)
	}
}

func TestHandler_GetWithReviewers_NotFound(t *testing.T) {
	h, mockPR, _ := setupTest(t)
	prID := uuid.New()

	mockPR.EXPECT().
		GetPullRequestWithReviewers(gomock.Any(), prID).
		Return(domain.PullRequest{}, e.ErrNotFound)

	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/pullRequest/get?pull_request_id="+prID.String(), nil)

	h.GetWithReviewers(c)

	if w.Code != http.StatusNotFound {
		t.Fatalf("Expected status %d, got %d", http.StatusNotFound, w.Code)
	}
}

func TestHandler_GetWithReviewers_InternalError(t *testing.T) {
	h, mockPR, _ := setupTest(t)
	prID := uuid.New()

	mockPR.EXPECT().
		GetPullRequestWithReviewers(gomock.Any(), prID).
		Return(domain.PullRequest{}, errors.New("internal error"))

	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/pullRequest/get?pull_request_id="+prID.String(), nil)

	h.GetWithReviewers(c)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("Expected status %d, got %d", http.StatusInternalServerError, w.Code)
	}
}

func ptrTime(t time.Time) *time.Time {
	return &t
}
