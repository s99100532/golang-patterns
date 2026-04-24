package product

import "time"

type Product struct {
	ID         uint `gorm:"primaryKey"`
	Name       string
	SKU        string `gorm:"uniqueIndex"`
	PriceCents int64
	CreatedAt  time.Time
	UpdatedAt  time.Time
}
