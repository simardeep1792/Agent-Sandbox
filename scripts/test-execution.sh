#!/bin/bash
set -euo pipefail

API_URL="${API_URL:-http://localhost:8080}"
API_KEY="${API_KEY:-test-key}"

echo "Testing code execution via API"

# Submit execution
echo "Submitting code for execution..."
RESPONSE=$(curl -s -X POST "$API_URL/v1/execute" \
  -H "Authorization: Bearer $API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "code": "import sys\nimport time\nprint(\"Python version:\", sys.version)\nprint(\"Starting computation...\")\nresult = sum(range(1000000))\nprint(\"Result:\", result)\ntime.sleep(1)\nprint(\"Done!\")",
    "timeout_seconds": 30
  }')

echo "Response: $RESPONSE"

# Extract execution ID
EXECUTION_ID=$(echo "$RESPONSE" | grep -o '"id":"[^"]*' | grep -o '[^"]*$')
echo "Execution ID: $EXECUTION_ID"

if [ -z "$EXECUTION_ID" ]; then
  echo "Failed to get execution ID"
  exit 1
fi

# Poll for status
echo "Checking execution status..."
for i in {1..30}; do
  STATUS_RESPONSE=$(curl -s "$API_URL/v1/execute/$EXECUTION_ID/status" \
    -H "Authorization: Bearer $API_KEY")
  
  STATUS=$(echo "$STATUS_RESPONSE" | grep -o '"status":"[^"]*' | grep -o '[^"]*$')
  echo "Attempt $i: Status = $STATUS"
  
  if [[ "$STATUS" == "completed" || "$STATUS" == "failed" || "$STATUS" == "timeout" ]]; then
    break
  fi
  
  sleep 2
done

# Get result
echo "Fetching execution result..."
RESULT=$(curl -s "$API_URL/v1/execute/$EXECUTION_ID/result" \
  -H "Authorization: Bearer $API_KEY")

echo "Execution result:"
echo "$RESULT" | python3 -m json.tool

# Test with malicious code (should be contained)
echo ""
echo "Testing sandbox isolation with resource exhaustion..."
MALICIOUS_RESPONSE=$(curl -s -X POST "$API_URL/v1/execute" \
  -H "Authorization: Bearer $API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "code": "# Try to consume memory\nbig_list = [0] * (10**9)",
    "timeout_seconds": 5
  }')

MALICIOUS_ID=$(echo "$MALICIOUS_RESPONSE" | grep -o '"id":"[^"]*' | grep -o '[^"]*$')
echo "Malicious execution ID: $MALICIOUS_ID"

sleep 10

MALICIOUS_RESULT=$(curl -s "$API_URL/v1/execute/$MALICIOUS_ID/result" \
  -H "Authorization: Bearer $API_KEY")

echo "Malicious execution result (should show memory limit or timeout):"
echo "$MALICIOUS_RESULT" | python3 -m json.tool