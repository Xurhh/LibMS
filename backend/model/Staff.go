package model

type Staff struct {
	Id       uint `gorm:"primary_key"`
	StaffId  uint
	Username string
	Password string
}
