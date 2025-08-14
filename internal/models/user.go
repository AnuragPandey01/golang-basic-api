package models

type User struct {
	BaseModel
	Name     string `json:"name" gorm:"not null"`
	Email    string `json:"email" gorm:"unique;index;not null"`
	Password string `json:"-" gorm:"not null"`

	Todos []Todo
}
