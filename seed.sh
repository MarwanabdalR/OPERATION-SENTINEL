#!/bin/bash

ORG_ID="00000000-0000-0000-0000-000000000000"
API_URL="http://localhost:8080/api/v1/alerts"

echo "Seeding Alert Vault..."

curl -s -X POST $API_URL \
  -H "Content-Type: application/json" \
  -H "X-Org-ID: $ORG_ID" \
  -d '{
    "member_id": "11111111-1111-1111-1111-111111111111",
    "app_domain": "chatgpt.com",
    "detection_types": ["pii", "credentials", "source_code"],
    "confidence_scores": {
      "pii": 0.95,
      "credentials": 0.6,
      "source_code": 0.8
    },
    "action_taken": "blocked"
  }' > /dev/null

curl -s -X POST $API_URL \
  -H "Content-Type: application/json" \
  -H "X-Org-ID: $ORG_ID" \
  -d '{
    "member_id": "22222222-2222-2222-2222-222222222222",
    "app_domain": "claude.ai",
    "detection_types": ["financial_data"],
    "confidence_scores": {
      "financial_data": 0.75
    },
    "action_taken": "warned"
  }' > /dev/null

curl -s -X POST $API_URL \
  -H "Content-Type: application/json" \
  -H "X-Org-ID: $ORG_ID" \
  -d '{
    "member_id": "33333333-3333-3333-3333-333333333333",
    "app_domain": "copilot.github.com",
    "detection_types": ["source_code"],
    "confidence_scores": {
      "source_code": 0.45
    },
    "action_taken": "monitored"
  }' > /dev/null

curl -s -X POST $API_URL \
  -H "Content-Type: application/json" \
  -H "X-Org-ID: $ORG_ID" \
  -d '{
    "member_id": "44444444-4444-4444-4444-444444444444",
    "app_domain": "gemini.google.com",
    "detection_types": ["internal_strategy"],
    "confidence_scores": {
      "internal_strategy": 0.2
    },
    "action_taken": "allowed"
  }' > /dev/null

echo "Seed complete! You should see 4 new alerts in the dashboard."
