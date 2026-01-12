package model

import "time"

type Book struct {
	BookId            uint   `gorm:"primaryKey"`
	Isbn              string `gorm:"type:varchar(20);uniqueIndex"`
	Title             string
	Author            string
	PublisherId       uint
	PublishDate       time.Time
	Price             float64
	TotalQuantity     int
	AvailableQuantity int

	Publisher Publisher `gorm:"foreignKey:PublisherId;references:PublisherId"`
}
