#!/bin/bash

# Test script for Russ Bassett Orders API
# Usage: ./test_api.sh

API_URL="http://localhost:8080"
API_KEY="secret123"

echo "Testing Russ Bassett Orders API"
echo "================================"

# Test health endpoint
echo -e "\n1. Testing health endpoint:"
curl -s -X GET "$API_URL/health" | jq .

# Test creating an order
echo -e "\n2. Creating a new order:"
CREATE_RESPONSE=$(curl -s -X POST "$API_URL/orders" \
  -H "Content-Type: application/json" \
  -H "X-API-Key: $API_KEY" \
  -d '{
    "client_name": "Tesla Motors",
    "project_type": "Control Room Console",
    "status": "Pending",
    "delivery_date": "2026-06-15T00:00:00Z"
  }')

echo "$CREATE_RESPONSE" | jq .
ORDER_ID=$(echo "$CREATE_RESPONSE" | jq -r '.id')

# Test getting all orders
echo -e "\n3. Getting all orders:"
curl -s -X GET "$API_URL/orders" \
  -H "X-API-Key: $API_KEY" | jq .

# Test getting order by ID
echo -e "\n4. Getting order by ID ($ORDER_ID):"
curl -s -X GET "$API_URL/orders/$ORDER_ID" \
  -H "X-API-Key: $API_KEY" | jq .

# Test filtering by status
echo -e "\n5. Filtering orders by status (Pending):"
curl -s -X GET "$API_URL/orders?status=Pending" \
  -H "X-API-Key: $API_KEY" | jq .

# Test updating an order
echo -e "\n6. Updating order ($ORDER_ID):"
curl -s -X PUT "$API_URL/orders/$ORDER_ID" \
  -H "Content-Type: application/json" \
  -H "X-API-Key: $API_KEY" \
  -d '{
    "client_name": "Tesla Motors",
    "project_type": "Control Room Console v2",
    "status": "In Progress",
    "delivery_date": "2026-07-01T00:00:00Z"
  }' | jq .

# Test deleting an order
echo -e "\n7. Deleting order ($ORDER_ID):"
curl -s -X DELETE "$API_URL/orders/$ORDER_ID" \
  -H "X-API-Key: $API_KEY" | jq .

# Verify deletion
echo -e "\n8. Verifying deletion (should return 404):"
curl -s -w "HTTP Status: %{http_code}\n" -X GET "$API_URL/orders/$ORDER_ID" \
  -H "X-API-Key: $API_KEY" | tail -1

echo -e "\nTest completed!"