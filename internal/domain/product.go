package domain

import (
	"time"
	"gorm.io/gorm"
)

type Product struct {
	ID          string
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   gorm.DeletedAt
	Name        string
	Description string
	Price       float64
	Quantity    int
	Unit        string 
	ImageURL    string
}