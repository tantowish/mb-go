package main

import (
	"github.com/joho/godotenv"
	"github.com/tantowish/mb-go/internal/handler/http"
	"github.com/tantowish/mb-go/internal/repository"
	"github.com/tantowish/mb-go/internal/usecase"
	pkggorm "github.com/tantowish/mb-go/pkg/gorm"
	"gorm.io/gorm"
)

var (
	GreetingHandler *http.GreetingHandler
	DB              *gorm.DB
)

func Init() {
	godotenv.Load()
	DB = pkggorm.InitGorm()

	greetingRepo := repository.NewGreetingRepo(DB)
	greetingUsecase := usecase.NewGreetingUsecase(greetingRepo)
	GreetingHandler = http.NewGreetingHandler(greetingUsecase)
}
