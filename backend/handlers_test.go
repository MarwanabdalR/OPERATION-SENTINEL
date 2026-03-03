package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

func setupTestDB(t *testing.T) (*pgxpool.Pool, func()) {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		t.Skip("Skipping integration test: DATABASE_URL not set")
	}

	pool, err := pgxpool.New(context.Background(), dbURL)
	if err != nil {
		t.Fatalf("Failed to connect to db: %v", err)
	}

	return pool, func() {
		pool.Close()
	}
}

func TestAlertIntegration_CreateAndRetrieve(t *testing.T) {
	pool, cleanup := setupTestDB(t)
	defer cleanup()

	handler := NewHandler(pool)
	router := chi.NewRouter()
	router.Post("/api/v1/alerts", handler.CreateAlert)
	router.Get("/api/v1/alerts/{id}", handler.GetAlert)
	router.Get("/api/v1/alerts", handler.ListAlerts)

	orgID := uuid.New()
	memberID := uuid.New()
	
	// 1. Create Alert
	reqBody := CreateAlertRequest{
		MemberID: memberID,
		AppDomain: "github.com",
		DetectionTypes: []string{"pii", "credentials"},
		ConfidenceScores: map[string]float64{"pii": 0.8},
		ActionTaken: "blocked",
	}
	bodyBytes, _ := json.Marshal(reqBody)
	
	req := httptest.NewRequest("POST", "/api/v1/alerts", bytes.NewBuffer(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Org-ID", orgID.String())
	rr := httptest.NewRecorder()
	
	router.ServeHTTP(rr, req)
	
	if rr.Code != http.StatusCreated {
		t.Fatalf("Expected status 201 Created, got %v. Body: %s", rr.Code, rr.Body.String())
	}
	
	var createdAlert Alert
	if err := json.Unmarshal(rr.Body.Bytes(), &createdAlert); err != nil {
		t.Fatalf("Failed to parse response: %v", err)
	}
	
	if createdAlert.Severity != "high" {
		t.Errorf("Expected severity 'high', got %v", createdAlert.Severity)
	}

	// 2. Retrieve Alert by ID
	reqGet := httptest.NewRequest("GET", "/api/v1/alerts/"+createdAlert.ID.String(), nil)
	reqGet.Header.Set("X-Org-ID", orgID.String())
	rrGet := httptest.NewRecorder()
	
	router.ServeHTTP(rrGet, reqGet)
	if rrGet.Code != http.StatusOK {
		t.Fatalf("Expected status 200 OK, got %v. Body: %s", rrGet.Code, rrGet.Body.String())
	}
	
	var fetchedAlert Alert
	json.Unmarshal(rrGet.Body.Bytes(), &fetchedAlert)
	if fetchedAlert.ID != createdAlert.ID {
		t.Errorf("Expected to fetch ID %v, got %v", createdAlert.ID, fetchedAlert.ID)
	}

	// 3. Test Pagination List (Cursor)
	reqList := httptest.NewRequest("GET", "/api/v1/alerts", nil)
	reqList.Header.Set("X-Org-ID", orgID.String())
	rrList := httptest.NewRecorder()
	
	router.ServeHTTP(rrList, reqList)
	if rrList.Code != http.StatusOK {
		t.Fatalf("Expected status 200 OK, got %v. Body: %s", rrList.Code, rrList.Body.String())
	}
	
	var listResp PaginationResponse
	json.Unmarshal(rrList.Body.Bytes(), &listResp)
	
	if len(listResp.Data) == 0 {
		t.Errorf("Expected at least one alert in list")
	}
	found := false
	for _, a := range listResp.Data {
		if a.ID == createdAlert.ID {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("Newly created alert not found in list")
	}
}
