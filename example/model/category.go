package model

type Category struct {
	ID   int64  `gorm:"primaryKey,autoIncrement"`
	Name string `gorm:"size:255;not null"`
}
