package model

type Post struct {
	ID         int64     `gorm:"primaryKey,autoIncrement"`
	CategoryID *int64    `gorm:"type:int"`
	Category   *Category `gorm:"foreignKey:CategoryID"`
	Title      string    `gorm:"size:255;not null"`
	Content    string    `gorm:"not null"`
}
