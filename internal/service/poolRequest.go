package service

import (
	"avito_task/internal/domain"
	"context"
	"math/rand/v2"

	"github.com/google/uuid"
)

type PRRepo interface {
	Create(ctx context.Context, pr domain.PullRequest) (domain.PullRequest, error)
	Get(ctx context.Context, id uuid.UUID) (domain.PullRequest, error)
	Update(ctx context.Context, pr domain.PullRequest) (domain.PullRequest, error)
	Merge(ctx context.Context, id uuid.UUID) (domain.PullRequest, error)
}

type PRService struct {
	prRepo         PRRepo
	prreviewerRepo PRReviewerRepo
	userRepo       UserRepo
	tx             TxManager
	rnd            *rand.Rand
}

func NewPRService(prRepo PRRepo, prreviewerRepo PRReviewerRepo, userRepo UserRepo, tx TxManager) *PRService {
	return &PRService{
		prRepo:         prRepo,
		prreviewerRepo: prreviewerRepo,
		userRepo:       userRepo,
		tx:             tx,
	}
}
func (s *PRService) Create(ctx context.Context, pr domain.PullRequest) (domain.PullRequest, error) {
	var out domain.PullRequest
	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		pr.Status = "OPEN"
		pr.NeedMoreReviewers = false

		author, err := s.userRepo.Get(ctx, pr.AuthorID)
		if err != nil {
			return err
		}

		created, err := s.prRepo.Create(ctx, pr)
		if err != nil {
			return err
		}

		actives, err := s.userRepo.ListActiveByTeam(ctx, author.TeamID)
		if err != nil {
			return err
		}

		candidates := make([]uuid.UUID, 0, len(actives))
		for _, u := range actives {
			if u.ID != author.ID {
				candidates = append(candidates, u.ID)
			}
		}
		s.rnd.Shuffle(len(candidates), func(i, j int) { candidates[i], candidates[j] = candidates[j], candidates[i] })

		assigned := 0
		for i := 0; i < len(candidates) && assigned < 2; i++ {
			if err := s.prreviewerRepo.Add(ctx, created.ID, candidates[i]); err != nil {
				return err
			}
			assigned++
		}

		if assigned < 2 {
			created.NeedMoreReviewers = true
			updated, err := s.prRepo.Update(ctx, created)
			if err != nil {
				return err
			}
			created = updated
		}

		out = created
		return nil
	})
	return out, err
}

func (s *PRService) Get(ctx context.Context, id uuid.UUID) (domain.PullRequest, error) {
	return s.prRepo.Get(ctx, id)
}

func (s *PRService) Update(ctx context.Context, pr domain.PullRequest) (domain.PullRequest, error) {
	var out domain.PullRequest
	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		current, err := s.prRepo.Get(ctx, pr.ID)
		if err != nil {
			return err
		}
		if current.Status == "MERGED" {
			return ErrMerged
		}
		updated, err := s.prRepo.Update(ctx, pr)
		if err != nil {
			return err
		}
		out = updated
		return nil
	})
	return out, err
}

func (s *PRService) Merge(ctx context.Context, id uuid.UUID) (domain.PullRequest, error) {
	return s.prRepo.Merge(ctx, id)
}
