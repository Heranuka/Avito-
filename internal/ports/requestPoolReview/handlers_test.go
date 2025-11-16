package requestpoolreview_test

import (
	"avito_task/internal/domain"
	requestpoolreview "avito_task/internal/ports/requestPoolReview"
	mock_requestpoolreview "avito_task/internal/ports/requestPoolReview/mocks"

	"log/slog"
	"os"

	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang/mock/gomock"
	"github.com/google/uuid"
)

func setupReviewTest(t *testing.T) (*requestpoolreview.Handler, *mock_requestpoolreview.MockPRReviewerLister, *mock_requestpoolreview.MockPRReviewerModifier, *mock_requestpoolreview.MockPRReviewerReassigner) {
	ctrl := gomock.NewController(t)
	lister := mock_requestpoolreview.NewMockPRReviewerLister(ctrl)
	modifier := mock_requestpoolreview.NewMockPRReviewerModifier(ctrl)
	reassigner := mock_requestpoolreview.NewMockPRReviewerReassigner(ctrl)
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	h := requestpoolreview.NewHandler(logger, lister, modifier, reassigner)
	return h, lister, modifier, reassigner
}

func TestListByPR_Success(t *testing.T) {
	h, mockLister, _, _ := setupReviewTest(t)
	prID := uuid.New()
	expectedReviewers := []string{"user1", "user2"}

	mockLister.EXPECT().
		ListByPR(gomock.Any(), prID).
		Return(expectedReviewers, nil)

	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/reviewers", h.ListByPR)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/reviewers?pull_request_id="+prID.String(), nil)
	req.Header.Set("Content-Type", "application/json")

	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("Expected %d got %d", http.StatusOK, w.Code)
	}
}

func TestAddReviewer_Success(t *testing.T) {
	h, _, mockModifier, _ := setupReviewTest(t)
	prID := uuid.New()
	reviewerID := uuid.New()

	mockModifier.EXPECT().
		Add(gomock.Any(), prID, reviewerID).
		Return(nil)

	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.POST("/reviewers/:id/add", h.AddReviewer)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/reviewers/"+prID.String()+"/add", strings.NewReader(`{"reviewer_id":"`+reviewerID.String()+`"}`))
	req.Header.Set("Content-Type", "application/json")

	router.ServeHTTP(w, req)

	if w.Code != http.StatusNoContent {
		t.Fatalf("Expected %d but got %d; body: %s", http.StatusNoContent, w.Code, w.Body.String())
	}
}

func TestRemoveReviewer_Success(t *testing.T) {
	h, _, mockModifier, _ := setupReviewTest(t)
	prID := uuid.New()
	reviewerID := uuid.New()

	mockModifier.EXPECT().
		Remove(gomock.Any(), prID, reviewerID).
		Return(nil)

	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.POST("/reviewers/:id/remove/:reviewer_id", h.RemoveReviewer)

	w := httptest.NewRecorder()
	url := "/reviewers/" + prID.String() + "/remove/" + reviewerID.String()
	req := httptest.NewRequest(http.MethodPost, url, nil)
	req.Header.Set("Content-Type", "application/json")

	router.ServeHTTP(w, req)

	if w.Code != http.StatusNoContent {
		t.Fatalf("Expected %d, got %d", http.StatusNoContent, w.Code)
	}
}

func TestReassignReviewer_Success(t *testing.T) {
	h, _, _, mockReassigner := setupReviewTest(t)
	prID := uuid.New()
	oldUserID := uuid.New()
	newUserID := uuid.New()

	expectedPR := domain.PullRequest{
		PullRequestId:     prID.String(),
		PullRequestName:   "pr-name",
		AuthorId:          "author-id",
		AssignedReviewers: []string{newUserID.String()},
		Status:            domain.PullRequestStatusOPEN,
		CreatedAt:         ptrTime(time.Now()),
	}

	mockReassigner.EXPECT().
		Reassign(gomock.Any(), prID, oldUserID).
		Return(expectedPR, newUserID, nil)

	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.POST("/reviewers/reassign", h.ReassignReviewer)

	reqBody := `{"pull_request_id":"` + prID.String() + `", "old_user_id":"` + oldUserID.String() + `"}`

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/reviewers/reassign", strings.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")

	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("Expected http.StatusOK, got %d", w.Code)
	}
}

func ptrTime(t time.Time) *time.Time { return &t }
