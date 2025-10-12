package usecase

import (
	"context"

	"github.com/tantowish/mb-go/internal/model"
	"github.com/tantowish/mb-go/internal/repository"
)

type GreetingUsecase struct {
	Repo repository.GreetingRepository
}

func NewGreetingUsecase(repo repository.GreetingRepository) *GreetingUsecase {
	return &GreetingUsecase{Repo: repo}
}

func (u *GreetingUsecase) GetGreeting(ctx context.Context) (*model.GreetingResponse, error) {
	g, err := u.Repo.GetGreeting(ctx)
	if err != nil {
		return nil, err
	}
	return &model.GreetingResponse{ID: g.ID, Message: g.Message}, nil
}
