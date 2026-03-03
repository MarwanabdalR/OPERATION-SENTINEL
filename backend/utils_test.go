package main

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestCalculateSeverity(t *testing.T) {
	tests := []struct {
		name     string
		scores   map[string]float64
		expected string
	}{
		{"critical (>0.9)", map[string]float64{"a": 0.5, "b": 0.95}, "critical"},
		{"high (>0.7)", map[string]float64{"a": 0.8}, "high"},
		{"medium (>0.4)", map[string]float64{"a": 0.45}, "medium"},
		{"low (<=0.4)", map[string]float64{"a": 0.3}, "low"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := calculateSeverity(tt.scores)
			if got != tt.expected {
				t.Errorf("expected %s, got %s", tt.expected, got)
			}
		})
	}
}

func TestEncodeDecodeCursor(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Nanosecond)
	id := uuid.New()

	cursor := encodeCursor(now, id)
	decodedTime, decodedID, err := decodeCursor(cursor)

	if err != nil {
		t.Fatalf("unexpected error decoding cursor: %v", err)
	}
	if !decodedTime.Equal(now) {
		t.Errorf("time mismatch. expected %v, got %v", now, decodedTime)
	}
	if decodedID != id {
		t.Errorf("ID mismatch. expected %v, got %v", id, decodedID)
	}
}
