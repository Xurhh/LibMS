package model

import "time"

type BookCopy struct {
	CopyId     uint `gorm:"primaryKey"`
	BookId     uint
	Location   string
	BookStatus BookStatus
	EntryDate  time.Time

	Book Book `gorm:"foreignKey:BookId;references:BookId"`
}

type BookStatus string

const (
	BookWait     BookStatus = "在馆可借"
	BookBorrowed BookStatus = "已借出"
	BookFixing   BookStatus = "维修中"
	BookLost     BookStatus = "已遗失"
)
