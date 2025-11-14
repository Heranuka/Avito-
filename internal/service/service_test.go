// internal/service/service_test.go
package service

import (
	"avito_task/internal/domain"
	"avito_task/internal/service/mocks"
	"context"
	randv2 "math/rand/v2"
	"testing"
	"time"

	"github.com/golang/mock/gomock"
	"github.com/google/uuid"
)

// простой стаб TxManager для тестов
type txManagerStub struct{}

func (txManagerStub) WithinTx(ctx context.Context, fn func(context.Context) error) error {
	return fn(ctx)
}

// ========== UserService ==========

func TestUserService_Create(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := mocks.NewMockUserRepo(ctrl)
	svc := NewUserService(mockRepo)

	ctx := context.Background()
	u := domain.User{ID: uuid.New(), Name: "john"}

	mockRepo.
		EXPECT().
		Create(ctx, u).
		Return(u, nil).
		Times(1)

	got, err := svc.Create(ctx, u)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if got.ID != u.ID {
		t.Fatalf("Create() ID = %v, want %v", got.ID, u.ID)
	}
}

func TestUserService_Get(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := mocks.NewMockUserRepo(ctrl)
	svc := NewUserService(mockRepo)

	ctx := context.Background()
	id := uuid.New()
	u := domain.User{ID: id, Name: "john"}

	mockRepo.
		EXPECT().
		Get(ctx, id).
		Return(u, nil).
		Times(1)

	got, err := svc.Get(ctx, id)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if got.ID != id {
		t.Fatalf("Get() ID = %v, want %v", got.ID, id)
	}
}

func TestUserService_ListActiveByTeam(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := mocks.NewMockUserRepo(ctrl)
	svc := NewUserService(mockRepo)

	ctx := context.Background()
	teamID := uuid.New()
	users := []*domain.User{
		{ID: uuid.New(), TeamID: teamID, IsActive: true},
		{ID: uuid.New(), TeamID: teamID, IsActive: true},
	}

	mockRepo.
		EXPECT().
		ListActiveByTeam(ctx, teamID).
		Return(users, nil).
		Times(1)

	got, err := svc.ListActiveByTeam(ctx, teamID)
	if err != nil {
		t.Fatalf("ListActiveByTeam() error = %v", err)
	}
	if len(got) != len(users) {
		t.Fatalf("len(ListActiveByTeam()) = %d, want %d", len(got), len(users))
	}
}

// ========== TeamService ==========

func TestTeamService_Create(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := mocks.NewMockTeamRepo(ctrl)
	svc := NewTeamService(mockRepo)

	ctx := context.Background()
	team := domain.Team{ID: uuid.New(), Name: "backend"}

	mockRepo.
		EXPECT().
		Create(ctx, team).
		Return(team, nil).
		Times(1)

	got, err := svc.Create(ctx, team)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if got.ID != team.ID {
		t.Fatalf("Create() ID = %v, want %v", got.ID, team.ID)
	}
}

func TestTeamService_Get(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := mocks.NewMockTeamRepo(ctrl)
	svc := NewTeamService(mockRepo)

	ctx := context.Background()
	id := uuid.New()
	team := domain.Team{ID: id, Name: "backend"}

	mockRepo.
		EXPECT().
		Get(ctx, id).
		Return(team, nil).
		Times(1)

	got, err := svc.Get(ctx, id)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if got.ID != id {
		t.Fatalf("Get() ID = %v, want %v", got.ID, id)
	}
}

func TestTeamService_GetByName(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := mocks.NewMockTeamRepo(ctrl)
	svc := NewTeamService(mockRepo)

	ctx := context.Background()
	name := "backend"
	team := domain.Team{ID: uuid.New(), Name: name}

	mockRepo.
		EXPECT().
		GetByName(ctx, name).
		Return(team, nil).
		Times(1)

	got, err := svc.GetByName(ctx, name)
	if err != nil {
		t.Fatalf("GetByName() error = %v", err)
	}
	if got.Name != name {
		t.Fatalf("GetByName() Name = %v, want %v", got.Name, name)
	}
}

// ========== PRReviewerService ==========

func TestPRReviewerService_Add_SuccessAndClearNeedMoreReviewers(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockPRR := mocks.NewMockPRReviewerRepo(ctrl)
	mockPR := mocks.NewMockPRRepo(ctrl)
	mockUser := mocks.NewMockUserRepo(ctrl)

	tx := txManagerStub{}
	svc := NewPRReviewerService(mockPRR, mockPR, mockUser, tx)

	ctx := context.Background()
	prID := uuid.New()
	reviewerID := uuid.New()
	authorID := uuid.New()
	teamID := uuid.New()

	pr := domain.PullRequest{
		ID:                prID,
		AuthorID:          authorID,
		Status:            "OPEN",
		NeedMoreReviewers: true,
	}

	reviewer := domain.User{
		ID:       reviewerID,
		TeamID:   teamID,
		IsActive: true,
	}
	author := domain.User{
		ID:       authorID,
		TeamID:   teamID,
		IsActive: true,
	}

	gomock.InOrder(
		mockPR.
			EXPECT().
			Get(ctx, prID).
			Return(pr, nil),
		mockPRR.
			EXPECT().
			CountByPR(ctx, prID).
			Return(1, nil),
		mockUser.
			EXPECT().
			Get(ctx, reviewerID).
			Return(reviewer, nil),
		mockUser.
			EXPECT().
			Get(ctx, authorID).
			Return(author, nil),
		mockPRR.
			EXPECT().
			Add(ctx, prID, reviewerID).
			Return(nil),
		mockPR.
			EXPECT().
			Update(ctx, gomock.Any()).
			Return(pr, nil),
	)

	err := svc.Add(ctx, prID, reviewerID)
	if err != nil {
		t.Fatalf("Add() error = %v", err)
	}
}

func TestPRReviewerService_Add_ErrMerged(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockPRR := mocks.NewMockPRReviewerRepo(ctrl)
	mockPR := mocks.NewMockPRRepo(ctrl)
	mockUser := mocks.NewMockUserRepo(ctrl)

	tx := txManagerStub{}
	svc := NewPRReviewerService(mockPRR, mockPR, mockUser, tx)

	ctx := context.Background()
	prID := uuid.New()
	reviewerID := uuid.New()
	authorID := uuid.New()

	pr := domain.PullRequest{
		ID:       prID,
		AuthorID: authorID,
		Status:   "MERGED",
	}

	mockPR.
		EXPECT().
		Get(ctx, prID).
		Return(pr, nil).
		Times(1)

	err := svc.Add(ctx, prID, reviewerID)
	if err != ErrMerged {
		t.Fatalf("Add() error = %v, want ErrMerged", err)
	}
}

func TestPRReviewerService_Add_ErrMaxReviewers(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockPRR := mocks.NewMockPRReviewerRepo(ctrl)
	mockPR := mocks.NewMockPRRepo(ctrl)
	mockUser := mocks.NewMockUserRepo(ctrl)

	tx := txManagerStub{}
	svc := NewPRReviewerService(mockPRR, mockPR, mockUser, tx)

	ctx := context.Background()
	prID := uuid.New()
	reviewerID := uuid.New()
	authorID := uuid.New()

	pr := domain.PullRequest{
		ID:       prID,
		AuthorID: authorID,
		Status:   "OPEN",
	}

	mockPR.
		EXPECT().
		Get(ctx, prID).
		Return(pr, nil).
		Times(1)

	mockPRR.
		EXPECT().
		CountByPR(ctx, prID).
		Return(2, nil).
		Times(1)

	err := svc.Add(ctx, prID, reviewerID)
	if err != ErrMaxReviewers {
		t.Fatalf("Add() error = %v, want ErrMaxReviewers", err)
	}
}

func TestPRReviewerService_Add_ErrInactiveReviewer(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockPRR := mocks.NewMockPRReviewerRepo(ctrl)
	mockPR := mocks.NewMockPRRepo(ctrl)
	mockUser := mocks.NewMockUserRepo(ctrl)

	tx := txManagerStub{}
	svc := NewPRReviewerService(mockPRR, mockPR, mockUser, tx)

	ctx := context.Background()
	prID := uuid.New()
	reviewerID := uuid.New()
	authorID := uuid.New()
	teamID := uuid.New()

	pr := domain.PullRequest{
		ID:       prID,
		AuthorID: authorID,
		Status:   "OPEN",
	}

	inactive := domain.User{
		ID:       reviewerID,
		TeamID:   teamID,
		IsActive: false,
	}

	mockPR.
		EXPECT().
		Get(ctx, prID).
		Return(pr, nil).
		Times(1)

	mockPRR.
		EXPECT().
		CountByPR(ctx, prID).
		Return(0, nil).
		Times(1)

	mockUser.
		EXPECT().
		Get(ctx, reviewerID).
		Return(inactive, nil).
		Times(1)

	err := svc.Add(ctx, prID, reviewerID)
	if err != ErrInactiveReviewer {
		t.Fatalf("Add() error = %v, want ErrInactiveReviewer", err)
	}
}
func TestPRReviewerService_Add_ErrSameAsAuthor(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockPRR := mocks.NewMockPRReviewerRepo(ctrl)
	mockPR := mocks.NewMockPRRepo(ctrl)
	mockUser := mocks.NewMockUserRepo(ctrl)

	tx := txManagerStub{}
	svc := NewPRReviewerService(mockPRR, mockPR, mockUser, tx)

	ctx := context.Background()
	prID := uuid.New()
	userID := uuid.New()
	teamID := uuid.New()

	pr := domain.PullRequest{
		ID:       prID,
		AuthorID: userID,
		Status:   "OPEN",
	}

	active := domain.User{
		ID:       userID,
		TeamID:   teamID,
		IsActive: true,
	}

	gomock.InOrder(
		// 1) Получаем PR
		mockPR.
			EXPECT().
			Get(ctx, prID).
			Return(pr, nil),

		// 2) Считаем уже назначенных ревьюеров (должно быть < 2)
		mockPRR.
			EXPECT().
			CountByPR(ctx, prID).
			Return(0, nil),

		// 3) Получаем ревьюера (userID)
		mockUser.
			EXPECT().
			Get(ctx, userID).
			Return(active, nil),

		// 4) Получаем автора (тот же userID)
		mockUser.
			EXPECT().
			Get(ctx, userID).
			Return(active, nil),
	)

	err := svc.Add(ctx, prID, userID)
	if err != ErrSameAsAuthor {
		t.Fatalf("Add() error = %v, want ErrSameAsAuthor", err)
	}
}

// ========== PRService ==========

func TestPRService_Create_AssignsReviewersAndSetsNeedMore(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockPRR := mocks.NewMockPRReviewerRepo(ctrl)
	mockPR := mocks.NewMockPRRepo(ctrl)
	mockUser := mocks.NewMockUserRepo(ctrl)

	tx := txManagerStub{}
	svc := NewPRService(mockPR, mockPRR, mockUser, tx)
	svc.rnd = randv2.New(randv2.NewPCG(uint64(time.Now().UnixNano()), 0))

	ctx := context.Background()
	authorID := uuid.New()
	teamID := uuid.New()

	author := domain.User{
		ID:       authorID,
		TeamID:   teamID,
		IsActive: true,
	}

	prInput := domain.PullRequest{
		AuthorID: authorID,
		Title:    "test PR",
	}

	created := domain.PullRequest{
		ID:                uuid.New(),
		AuthorID:          authorID,
		Title:             "test PR",
		Status:            "OPEN",
		NeedMoreReviewers: false,
	}

	u1 := &domain.User{ID: uuid.New(), TeamID: teamID, IsActive: true}
	u2 := &domain.User{ID: uuid.New(), TeamID: teamID, IsActive: true}
	u3 := &domain.User{ID: uuid.New(), TeamID: teamID, IsActive: true}

	mockUser.
		EXPECT().
		Get(ctx, authorID).
		Return(author, nil).
		Times(1)

	mockPR.
		EXPECT().
		Create(ctx, gomock.AssignableToTypeOf(domain.PullRequest{})).
		Return(created, nil).
		Times(1)

	mockUser.
		EXPECT().
		ListActiveByTeam(ctx, teamID).
		Return([]*domain.User{u1, u2, u3}, nil).
		Times(1)

	mockPRR.
		EXPECT().
		Add(ctx, created.ID, gomock.Any()).
		Return(nil).
		Times(2)

	got, err := svc.Create(ctx, prInput)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if got.AuthorID != authorID {
		t.Fatalf("Create() AuthorID = %v, want %v", got.AuthorID, authorID)
	}
}

func TestPRService_Update_ErrMerged(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockPRR := mocks.NewMockPRReviewerRepo(ctrl)
	mockPR := mocks.NewMockPRRepo(ctrl)
	mockUser := mocks.NewMockUserRepo(ctrl)

	tx := txManagerStub{}
	svc := NewPRService(mockPR, mockPRR, mockUser, tx)

	ctx := context.Background()
	id := uuid.New()

	current := domain.PullRequest{
		ID:     id,
		Status: "MERGED",
	}

	mockPR.
		EXPECT().
		Get(ctx, id).
		Return(current, nil).
		Times(1)

	_, err := svc.Update(ctx, domain.PullRequest{ID: id, Title: "new"})
	if err != ErrMerged {
		t.Fatalf("Update() error = %v, want ErrMerged", err)
	}
}

func TestPRService_Update_Success(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockPRR := mocks.NewMockPRReviewerRepo(ctrl)
	mockPR := mocks.NewMockPRRepo(ctrl)
	mockUser := mocks.NewMockUserRepo(ctrl)

	tx := txManagerStub{}
	svc := NewPRService(mockPR, mockPRR, mockUser, tx)

	ctx := context.Background()
	id := uuid.New()

	current := domain.PullRequest{
		ID:     id,
		Status: "OPEN",
	}

	updated := domain.PullRequest{
		ID:     id,
		Status: "OPEN",
		Title:  "updated",
	}

	gomock.InOrder(
		mockPR.
			EXPECT().
			Get(ctx, id).
			Return(current, nil),
		mockPR.
			EXPECT().
			Update(ctx, domain.PullRequest{ID: id, Status: "OPEN", Title: "updated"}).
			Return(updated, nil),
	)

	got, err := svc.Update(ctx, domain.PullRequest{ID: id, Status: "OPEN", Title: "updated"})
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	if got.Title != "updated" {
		t.Fatalf("Update() Title = %v, want %v", got.Title, "updated")
	}
}

func TestPRService_Get(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockPRR := mocks.NewMockPRReviewerRepo(ctrl)
	mockPR := mocks.NewMockPRRepo(ctrl)
	mockUser := mocks.NewMockUserRepo(ctrl)

	tx := txManagerStub{}
	svc := NewPRService(mockPR, mockPRR, mockUser, tx)

	ctx := context.Background()
	id := uuid.New()
	pr := domain.PullRequest{ID: id, Title: "test"}

	mockPR.
		EXPECT().
		Get(ctx, id).
		Return(pr, nil).
		Times(1)

	got, err := svc.Get(ctx, id)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if got.ID != id {
		t.Fatalf("Get() ID = %v, want %v", got.ID, id)
	}
}

func TestPRService_Merge(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockPRR := mocks.NewMockPRReviewerRepo(ctrl)
	mockPR := mocks.NewMockPRRepo(ctrl)
	mockUser := mocks.NewMockUserRepo(ctrl)

	tx := txManagerStub{}
	svc := NewPRService(mockPR, mockPRR, mockUser, tx)

	ctx := context.Background()
	id := uuid.New()
	pr := domain.PullRequest{ID: id, Status: "MERGED"}

	mockPR.
		EXPECT().
		Merge(ctx, id).
		Return(pr, nil).
		Times(1)

	got, err := svc.Merge(ctx, id)
	if err != nil {
		t.Fatalf("Merge() error = %v", err)
	}
	if got.Status != "MERGED" {
		t.Fatalf("Merge() Status = %v, want MERGED", got.Status)
	}
}
