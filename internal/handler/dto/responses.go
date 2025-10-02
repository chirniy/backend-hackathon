package dto

import (
	"black-pearl/backend-hackathon/internal/domain/prize/entity"
)

type GetPetResp struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Age  int    `json:"age"`
	Exp  int    `json:"exp"`
}

type GetPrizesResp struct {
	Prizes []entity.Prize `json:"prizes"`
}

type SectionWithItemsResp struct {
	ID    int64             `json:"id"`
	Title string            `json:"title"`
	Items []SectionItemResp `json:"items"`
}

type QuizResp struct {
	ID            int64    `json:"id"`
	Title         string   `json:"title"`
	Content       string   `json:"content"`
	Options       []string `json:"options"`
	CorrectAnswer string   `json:"correctAnswer"`
}

type TheoryResp struct {
	ID      int64  `json:"id"`
	Title   string `json:"title"`
	Content string `json:"content"`
}

type TaskResp struct {
	ID    int    `json:"ID"`
	Title string `json:"Title"`
}

type SectionItemResp struct {
	SectionID int64  `json:"sectionID"`
	IsTest    bool   `json:"isTest"`
	Title     string `json:"title"`
	ItemID    int64  `json:"itemID"`
}
