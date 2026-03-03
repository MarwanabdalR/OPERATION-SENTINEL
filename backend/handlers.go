package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Handler struct {
	pool *pgxpool.Pool
}

func NewHandler(pool *pgxpool.Pool) *Handler {
	return &Handler{pool: pool}
}

func respondJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(payload)
}

func respondError(w http.ResponseWriter, status int, message string) {
	respondJSON(w, status, map[string]string{"error": message})
}

func getOrgID(r *http.Request) (uuid.UUID, error) {
	orgIDStr := r.Header.Get("X-Org-ID")
	if orgIDStr == "" {
		return uuid.Nil, fmt.Errorf("X-Org-ID header is required")
	}
	return uuid.Parse(orgIDStr)
}

func (h *Handler) CreateAlert(w http.ResponseWriter, r *http.Request) {
	orgID, err := getOrgID(r)
	if err != nil {
		respondError(w, http.StatusUnauthorized, "invalid or missing X-Org-ID")
		return
	}

	var req CreateAlertRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid payload")
		return
	}

	if req.MemberID == uuid.Nil || req.AppDomain == "" || len(req.DetectionTypes) == 0 {
		respondError(w, http.StatusBadRequest, "missing required fields")
		return
	}
	for _, score := range req.ConfidenceScores {
		if score < 0.0 || score > 1.0 {
			respondError(w, http.StatusBadRequest, "confidence scores must be between 0.0 and 1.0")
			return
		}
	}

	severity := calculateSeverity(req.ConfidenceScores)

	query := `
        INSERT INTO alerts (org_id, member_id, app_domain, detection_types, confidence_scores, action_taken, severity)
        VALUES ($1, $2, $3, $4, $5, $6, $7)
        RETURNING id, org_id, member_id, app_domain, detection_types, confidence_scores, action_taken, severity, status, created_at
    `
	var alert Alert
	err = h.pool.QueryRow(context.Background(), query,
		orgID, req.MemberID, req.AppDomain, req.DetectionTypes, req.ConfidenceScores, req.ActionTaken, severity,
	).Scan(&alert.ID, &alert.OrgID, &alert.MemberID, &alert.AppDomain, &alert.DetectionTypes, &alert.ConfidenceScores, &alert.ActionTaken, &alert.Severity, &alert.Status, &alert.CreatedAt)

	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to insert alert")
		return
	}

	respondJSON(w, http.StatusCreated, alert)
}

func (h *Handler) ListAlerts(w http.ResponseWriter, r *http.Request) {
	orgID, err := getOrgID(r)
	if err != nil {
		respondError(w, http.StatusUnauthorized, "invalid or missing X-Org-ID")
		return
	}

	cursor := r.URL.Query().Get("page_token")
	severityFilter := r.URL.Query().Get("severity")

	var query string
	var args []interface{}
	argCount := 1

	query = "SELECT id, org_id, member_id, app_domain, detection_types, confidence_scores, action_taken, severity, status, feedback, justification_text, created_at FROM alerts WHERE org_id = $1"
	args = append(args, orgID)

	if severityFilter != "" {
		argCount++
		query += fmt.Sprintf(" AND severity = $%d", argCount)
		args = append(args, severityFilter)
	}

	if cursor != "" {
		createdAt, id, err := decodeCursor(cursor)
		if err != nil {
			respondError(w, http.StatusBadRequest, "invalid cursor format")
			return
		}
		argCount++
		query += fmt.Sprintf(" AND (created_at, id) < ($%d, $%d)", argCount, argCount+1)
		args = append(args, createdAt, id)
		argCount += 1
	}

	query += " ORDER BY created_at DESC, id DESC LIMIT 50"

	rows, err := h.pool.Query(context.Background(), query, args...)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to fetch alerts")
		return
	}
	defer rows.Close()

	alerts := []Alert{}
	for rows.Next() {
		var a Alert
		err := rows.Scan(&a.ID, &a.OrgID, &a.MemberID, &a.AppDomain, &a.DetectionTypes, &a.ConfidenceScores, &a.ActionTaken, &a.Severity, &a.Status, &a.Feedback, &a.JustificationText, &a.CreatedAt)
		if err != nil {
			respondError(w, http.StatusInternalServerError, "failed to scan alert")
			return
		}
		alerts = append(alerts, a)
	}

	var nextCursor string
	if len(alerts) == 50 { 
		lastAlert := alerts[len(alerts)-1]
		nextCursor = encodeCursor(lastAlert.CreatedAt, lastAlert.ID)
	}

	respondJSON(w, http.StatusOK, PaginationResponse{
		Data:       alerts,
		NextCursor: nextCursor,
	})
}

func (h *Handler) GetAlert(w http.ResponseWriter, r *http.Request) {
	orgID, err := getOrgID(r)
	if err != nil {
		respondError(w, http.StatusUnauthorized, "invalid or missing X-Org-ID")
		return
	}
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid alert ID format")
		return
	}

	var a Alert
	query := `SELECT id, org_id, member_id, app_domain, detection_types, confidence_scores, action_taken, severity, status, feedback, justification_text, created_at FROM alerts WHERE id = $1 AND org_id = $2`
	err = h.pool.QueryRow(context.Background(), query, id, orgID).Scan(&a.ID, &a.OrgID, &a.MemberID, &a.AppDomain, &a.DetectionTypes, &a.ConfidenceScores, &a.ActionTaken, &a.Severity, &a.Status, &a.Feedback, &a.JustificationText, &a.CreatedAt)
	if err != nil {
		respondError(w, http.StatusNotFound, "alert not found")
		return
	}
	respondJSON(w, http.StatusOK, a)
}

func (h *Handler) SubmitFeedback(w http.ResponseWriter, r *http.Request) {
	orgID, err := getOrgID(r)
	if err != nil {
		respondError(w, http.StatusUnauthorized, "invalid or missing X-Org-ID")
		return
	}
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid alert ID format")
		return
	}

	var req FeedbackRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid payload")
		return
	}
	if req.Verdict != "true_positive" && req.Verdict != "false_positive" {
		respondError(w, http.StatusBadRequest, "verdict must be true_positive or false_positive")
		return
	}

	feedbackJSON := map[string]interface{}{"verdict": req.Verdict}

	query := `UPDATE alerts SET status = 'reviewed', feedback = $1, justification_text = $2 WHERE id = $3 AND org_id = $4 RETURNING id`
	var updatedID uuid.UUID
	err = h.pool.QueryRow(context.Background(), query, feedbackJSON, req.Comment, id, orgID).Scan(&updatedID)
	if err != nil {
		respondError(w, http.StatusNotFound, "alert not found or could not be updated")
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{"message": "feedback submitted"})
}
