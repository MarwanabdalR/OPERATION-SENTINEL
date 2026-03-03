package main

import (
	"time"
	"github.com/google/uuid"
)

type Alert struct {
	ID                uuid.UUID              `json:"id"`
	OrgID             uuid.UUID              `json:"org_id"`
	MemberID          uuid.UUID              `json:"member_id"`
	AppDomain         string                 `json:"app_domain"`
	DetectionTypes    []string               `json:"detection_types"`
	ConfidenceScores  map[string]float64     `json:"confidence_scores"`
	ActionTaken       string                 `json:"action_taken"`
	Severity          string                 `json:"severity"`
	Status            string                 `json:"status"`
	Feedback          map[string]interface{} `json:"feedback,omitempty"`
	JustificationText *string                `json:"justification_text,omitempty"`
	CreatedAt         time.Time              `json:"created_at"`
}

type CreateAlertRequest struct {
	MemberID         uuid.UUID          `json:"member_id"`
	AppDomain        string             `json:"app_domain"`
	DetectionTypes   []string           `json:"detection_types"`
	ConfidenceScores map[string]float64 `json:"confidence_scores"`
	ActionTaken      string             `json:"action_taken"`
}

type FeedbackRequest struct {
	Verdict string `json:"verdict"`
	Comment string `json:"comment,omitempty"`
}

type PaginationResponse struct {
	Data       []Alert `json:"data"`
	NextCursor string  `json:"next_cursor"`
}
