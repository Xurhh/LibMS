package model

import "gorm.io/gorm/utils"

type ReaderCategory struct {
	CategoryId         uint `gorm:"primaryKey"`
	CategoryName       CategoryName
	MaxBorrowLimit     int
	BorrowDurationDays int
}

func NewCategory(id uint) ReaderCategory {
	switch id {
	case 1:
		return ReaderCategory{id, readerL1, 10, 30}

	case 2:

		return ReaderCategory{id, readerL2, 15, 60}

	case 3:
		return ReaderCategory{id, readerL3, 20, 90}
	default:
		panic("error id:" + utils.ToString(id))
	}
}

type CategoryName string

const (
	readerL1 CategoryName = "本科生"
	readerL2 CategoryName = "研究生"
	readerL3 CategoryName = "教职工"
)
