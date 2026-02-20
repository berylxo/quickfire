package models

import "gorm.io/gorm"

type Quiz struct {
	gorm.Model
	Title           string     `json:"title" gorm:"not null"`
	Description     *string    `json:"description"`
	CategoryID      uint       `json:"category_id"`
	Category        Category   `json:"category"`
	CreatorID       uint       `json:"creator_id"`
	Creator         User       `json:"creator"`
	IsPublic        *bool      `json:"is_public" gorm:"default:true"`
	TimeLimit       *int       `json:"time_limit" gorm:"default:60"`
	AttemptsAllowed *int       `json:"attempts_allowed" gorm:"default:1"`
	Questions       []Question `json:"questions"`
}

type Category struct {
	gorm.Model

	CatgoryName string
}

type Question struct {
	gorm.Model

	QuizID            uint
	Text              string `gorm:"type:text;not null"`
	Type              string `gorm:"not null"`
	ScoreValue        int    `gorm:"default:1"`
	Answers           []Answer
	CorrectAnswerText *string `gorm:"type:text"`
}

type Answer struct {
	gorm.Model

	QuestionID uint
	Text       *string `gorm:"type:text;not null"`
	ImageURL   *string `gorm:"type:text"` // For image-based aswers
	IsCorrect  bool    `gorm:"default:false"`
}
