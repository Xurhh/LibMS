package model

import (
	"time"
)

type Reader struct {
	ReaderId         uint `gorm:"primaryKey"`
	Name             string
	Gender           Gender `gorm:"type:enum('男','女','未知')"`
	Contact          string
	RegistrationDate time.Time
	CategoryId       uint
	BorrowedCount    int
	PasswordHash     string

	ReaderCategory ReaderCategory `gorm:"foreignKey:CategoryId;references:CategoryId"`
}

type Gender string

const (
	Male    Gender = "男"
	Female  Gender = "女"
	Unknown Gender = "未知"
)
