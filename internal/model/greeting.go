package model

import "time"

type Greeting struct {
	ID        uint   `gorm:"primaryKey"`
	Message   string `gorm:"size:255"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

type GreetingResponse struct {
	ID      uint   `json:"id"`
	Message string `json:"message"`
}
