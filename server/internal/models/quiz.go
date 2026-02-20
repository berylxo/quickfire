package models

import "gorm.io/gorm"

type Category struct {
	gorm.Model
	CategoryName string `json:"category_name" gorm:"not null"`
}

type Quiz struct {
	gorm.Model
	Title           string     `json:"title" gorm:"not null"`
	Description     *string    `json:"description"`
	CategoryID      uint       `json:"category_id"`
	Category        Category   `json:"category" gorm:"constraint:OnUpdate:CASCADE,OnDelete:SET NULL;"`
	CreatorID       uint       `json:"creator_id"`
	Creator         User       `json:"creator" gorm:"constraint:OnUpdate:CASCADE,OnDelete:SET NULL;"`
	IsPublic        bool       `json:"is_public" gorm:"default:true"`
	TimeLimit       int        `json:"time_limit" gorm:"default:60"`
	AttemptsAllowed int        `json:"attempts_allowed" gorm:"default:1"`
	Questions       []Question `json:"questions" gorm:"foreignKey:QuizID"`
}

type Question struct {
	gorm.Model
	QuizID     uint     `json:"quiz_id"`
	Text       string   `json:"text" gorm:"type:text;not null"`
	ImageURL   *string  `json:"image_url" gorm:"type:text"`
	ScoreValue int      `json:"score_value" gorm:"default:1"`
	Answers    []Answer `json:"answers" gorm:"foreignKey:QuestionID;constraint:OnDelete:CASCADE"`
}

type Answer struct {
	gorm.Model
	QuestionID uint    `json:"question_id"`
	Text       string  `json:"text" gorm:"type:text;not null"`
	ImageURL   *string `json:"image_url" gorm:"type:text"`
	IsCorrect  bool    `json:"is_correct" gorm:"default:false"`
}
