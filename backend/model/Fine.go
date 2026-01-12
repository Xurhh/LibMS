package model

import "time"

type Fine struct {
	FineId      uint `gorm:"primaryKey"`
	ReaderId    uint
	RecordId    uint
	Amount      float64 `gorm:"type:decimal(10,2);"`
	Reason      string
	IssueDate   time.Time
	PaymentDate time.Time
	Status      Status `gorm:"type:enum('已缴费', '未缴费')"`

	Reader       Reader       `gorm:"foreignKey:ReaderId;references:ReaderId;"`
	BorrowRecord BorrowRecord `gorm:"foreignKey:RecordId;references:RecordId;"`
}

type Status string

const (
	Payed Status = "已缴费"
	Unpay Status = "未缴费"
)
