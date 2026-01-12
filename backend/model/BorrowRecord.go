package model

import "time"

type BorrowRecord struct {
	RecordId     uint `gorm:"primaryKey"`
	ReaderId     uint
	CopyId       uint
	BorrowData   time.Time
	DueDate      time.Time
	ReturnDate   time.Time
	BorrowStatus BorrowStatus

	Reader   Reader   `gorm:"foreignKey:ReaderId;references:ReaderID"`
	BookCopy BookCopy `gorm:"foreignKey:CopyId;references:CopyId"`
}

type BorrowStatus string

const (
	OnBorrow    BorrowStatus = "借阅中"
	Return      BorrowStatus = "已归还"
	DelayReturn BorrowStatus = "逾期归还"
	Lost        BorrowStatus = "遗失"
)
