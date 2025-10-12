package main

import (
	"log"

	"github.com/labstack/echo/v4"
	"github.com/tantowish/mb-go/pkg/utils"
)

func main() {
	Init()
	e := echo.New()
	RegisterRoutes(e)
	port := utils.GetEnv("PORT", "8080")
	if err := e.Start(":" + port); err != nil {
		log.Fatal(err)
	}
}

func RegisterRoutes(e *echo.Echo) {
	e.GET("/greeting", GreetingHandler.GetGreeting)
}
