package models

type Sample struct {
	ID        uint   `gorm:"primaryKey" json:id`
	FirstName string `json:firstName`
	LastName  string `json:lastName`
	Email     string `gorm:"unique;not null" json:email`
}
