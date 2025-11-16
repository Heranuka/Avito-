package poolrequest

import (
	"avito_task/internal/domain"
	"avito_task/pkg/e"
	"context"
	"math/rand"
	"time"

	"github.com/google/uuid"
)

//go:generate mockgen -source=poolRequest.go -destination=mocks/mock.go
type PRRepo interface {
	Create(ctx context.Context, pr domain.PullRequest) (domain.PullRequest, error)
	Get(ctx context.Context, id uuid.UUID) (domain.PullRequest, error)
	Update(ctx context.Context, pr domain.PullRequest) (domain.PullRequest, error)
	Merge(ctx context.Context, id uuid.UUID) (domain.PullRequest, error)
}

type UserRepo interface {
	Get(ctx context.Context, id uuid.UUID) (domain.User, error)
	ListActiveByTeam(ctx context.Context, teamName string) ([]domain.User, error)
}

type PRReviewerRepo interface {
	Add(ctx context.Context, prID uuid.UUID, reviewerID uuid.UUID) error
}

type PRReviewerLister interface {
	ListByPR(ctx context.Context, prID uuid.UUID) ([]string, error)
}

type TxManager interface {
	WithinTx(ctx context.Context, fn func(ctx context.Context) error) error
}

type PRService struct {
	prRepo           PRRepo
	prreviewerRepo   PRReviewerRepo
	userRepo         UserRepo
	prReviewerLister PRReviewerLister
	tx               TxManager
	rnd              *rand.Rand
}

func NewPRService(prRepo PRRepo, prreviewerRepo PRReviewerRepo, userRepo UserRepo, prReviewerLister PRReviewerLister, tx TxManager) *PRService {
	return &PRService{
		prRepo:           prRepo,
		prreviewerRepo:   prreviewerRepo,
		userRepo:         userRepo,
		prReviewerLister: prReviewerLister,
		tx:               tx,
		rnd:              rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}
func (s *PRService) Create(ctx context.Context, pr domain.PullRequest) (domain.PullRequest, error) {
	var out domain.PullRequest
	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		pr.Status = "OPEN"

		authorID, err := uuid.Parse(pr.AuthorId)
		if err != nil {
			return e.Wrap("invalid author UUID", err)
		}
		author, err := s.userRepo.Get(ctx, authorID)
		if err != nil {
			return err
		}

		created, err := s.prRepo.Create(ctx, pr)
		if err != nil {
			return err
		}

		prID, err := uuid.Parse(created.PullRequestId)
		if err != nil {
			return e.Wrap("invalid pull request UUID", err)
		}

		actives, err := s.userRepo.ListActiveByTeam(ctx, author.TeamName)
		if err != nil {
			return err
		}

		candidates := make([]uuid.UUID, 0, len(actives))
		for _, u := range actives {
			userID, err := uuid.Parse(u.UserId)
			if err != nil {
				continue // или логировать ошибку
			}
			if userID != authorID {
				candidates = append(candidates, userID)
			}
		}
		s.rnd.Shuffle(len(candidates), func(i, j int) { candidates[i], candidates[j] = candidates[j], candidates[i] })

		assigned := 0
		for i := 0; i < len(candidates) && assigned < 2; i++ {
			if err := s.prreviewerRepo.Add(ctx, prID, candidates[i]); err != nil {
				return err
			}
			assigned++
		}

		// Дополнительную логику допуска ревьювера можно вынести в отдельный сервис/флаг

		out = created
		return nil
	})
	return out, err
}

func (s *PRService) Get(ctx context.Context, id uuid.UUID) (domain.PullRequest, error) {
	return s.prRepo.Get(ctx, id)
}

func (s *PRService) Merge(ctx context.Context, id uuid.UUID) (domain.PullRequest, error) {
	return s.prRepo.Merge(ctx, id)
}

func (s *PRService) GetPullRequestWithReviewers(ctx context.Context, prID uuid.UUID) (domain.PullRequest, error) {
	pr, err := s.prRepo.Get(ctx, prID)
	if err != nil {
		return domain.PullRequest{}, err
	}

	reviewers, err := s.prReviewerLister.ListByPR(ctx, prID)
	if err != nil {
		return domain.PullRequest{}, err
	}

	pr.AssignedReviewers = reviewers
	return pr, nil
}

func (s *PRService) GetWithReviewers(ctx context.Context, prID uuid.UUID) (domain.PullRequest, error) {
	pr, err := s.prRepo.Get(ctx, prID)
	if err != nil {
		return domain.PullRequest{}, err
	}

	reviewers, err := s.prReviewerLister.ListByPR(ctx, prID)
	if err != nil {
		return domain.PullRequest{}, err
	}

	pr.AssignedReviewers = reviewers
	return pr, nil
}
