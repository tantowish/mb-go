package gorm

import (
	"fmt"
	"log"

	"github.com/tantowish/mb-go/internal/model"
	"github.com/tantowish/mb-go/pkg/utils"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func InitGorm() *gorm.DB {
	url := utils.GetEnv("DATABASE_URL", "postgres://postgres:password@localhost:5432/mb_go?sslmode=disable")
	fmt.Println(url)
	db, err := gorm.Open(postgres.Open(url), &gorm.Config{})
	if err != nil {
		log.Fatal(err)
	}
	db.AutoMigrate(&model.Greeting{})
	return db
}
