package model

type Publisher struct {
	PublisherId   uint `gorm:"primaryKey"`
	PublisherName string
	Address       string
	ContactPerson string
	Phone         string
}
