package http

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/tantowish/mb-go/internal/usecase"
)

type GreetingHandler struct {
	Usecase *usecase.GreetingUsecase
}

func NewGreetingHandler(usecase *usecase.GreetingUsecase) *GreetingHandler {
	return &GreetingHandler{Usecase: usecase}
}

func (h *GreetingHandler) GetGreeting(c echo.Context) error {
	res, err := h.Usecase.GetGreeting(c.Request().Context())
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, res)
}
