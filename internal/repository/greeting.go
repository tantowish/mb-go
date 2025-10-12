package repository

import (
	"context"
	"time"

	"github.com/tantowish/mb-go/internal/model"
	"gorm.io/gorm"
)

type GreetingRepository interface {
	GetGreeting(ctx context.Context) (*model.Greeting, error)
}

type greetingRepo struct {
	DB      *gorm.DB
	timeout time.Duration
}

func NewGreetingRepo(db *gorm.DB) GreetingRepository {
	return &greetingRepo{
		DB:      db,
		timeout: 5 * time.Second,
	}
}

func (r *greetingRepo) GetGreeting(ctx context.Context) (*model.Greeting, error) {
	var greeting model.Greeting
	if err := r.DB.WithContext(ctx).First(&greeting).Error; err != nil {
		return nil, err
	}
	return &greeting, nil
}
