#!/bin/bash

set -e

API_BASE="http://localhost:8080/api/v1"

echo "=== Testing Event Sourcing Ledger API ==="

# Test 1: Create Account
echo "1. Creating account..."
ACCOUNT_RESPONSE=$(curl -s -X POST "$API_BASE/accounts" \
  -H "Content-Type: application/json" \
  -d '{
    "account_number": "ACC001",
    "initial_cash": 10000.00
  }')
echo "Account created: $ACCOUNT_RESPONSE"

# Test 2: Add Cash to Account
echo "2. Adding cash to account..."
ADD_CASH_RESPONSE=$(curl -s -X POST "$API_BASE/accounts/ACC001/cash" \
  -H "Content-Type: application/json" \
  -d '{
    "amount": 5000.00,
    "reason": "Additional deposit"
  }')
echo "Cash added: $ADD_CASH_RESPONSE"

# Test 3: Add Stock to Account
echo "3. Adding stock to account..."
ADD_STOCK_RESPONSE=$(curl -s -X POST "$API_BASE/accounts/ACC001/stock" \
  -H "Content-Type: application/json" \
  -d '{
    "symbol": "AAPL",
    "quantity": 100,
    "reason": "Initial stock allocation"
  }')
echo "Stock added: $ADD_STOCK_RESPONSE"

# Test 4: Get Account
echo "4. Getting account details..."
ACCOUNT_DETAILS=$(curl -s -X GET "$API_BASE/accounts/ACC001")
echo "Account details: $ACCOUNT_DETAILS"

# Test 5: Create Buy Order
echo "5. Creating buy order..."
BUY_ORDER_RESPONSE=$(curl -s -X POST "$API_BASE/orders" \
  -H "Content-Type: application/json" \
  -d '{
    "account_number": "ACC001",
    "symbol": "MSFT",
    "order_type": "BUY",
    "quantity": 50,
    "price": 300.00
  }')
echo "Buy order created: $BUY_ORDER_RESPONSE"

# Extract order ID from response
BUY_ORDER_ID=$(echo $BUY_ORDER_RESPONSE | grep -o '"id":"[^"]*"' | cut -d'"' -f4)
echo "Buy Order ID: $BUY_ORDER_ID"

# Test 6: Create Sell Order
echo "6. Creating sell order..."
SELL_ORDER_RESPONSE=$(curl -s -X POST "$API_BASE/orders" \
  -H "Content-Type: application/json" \
  -d '{
    "account_number": "ACC001",
    "symbol": "AAPL",
    "order_type": "SELL",
    "quantity": 25,
    "price": 150.00
  }')
echo "Sell order created: $SELL_ORDER_RESPONSE"

# Extract sell order ID from response
SELL_ORDER_ID=$(echo $SELL_ORDER_RESPONSE | grep -o '"id":"[^"]*"' | cut -d'"' -f4)
echo "Sell Order ID: $SELL_ORDER_ID"

# Test 7: Execute Buy Order (Partial)
echo "7. Executing buy order (partial)..."
EXECUTE_BUY_RESPONSE=$(curl -s -X POST "$API_BASE/orders/$BUY_ORDER_ID/execute" \
  -H "Content-Type: application/json" \
  -d '{
    "quantity": 30,
    "price": 295.00
  }')
echo "Buy order executed: $EXECUTE_BUY_RESPONSE"

# Test 8: Execute Sell Order (Full)
echo "8. Executing sell order (full)..."
EXECUTE_SELL_RESPONSE=$(curl -s -X POST "$API_BASE/orders/$SELL_ORDER_ID/execute" \
  -H "Content-Type: application/json" \
  -d '{
    "quantity": 25,
    "price": 155.00
  }')
echo "Sell order executed: $EXECUTE_SELL_RESPONSE"

# Test 9: Get Buy Order Details
echo "9. Getting buy order details..."
BUY_ORDER_DETAILS=$(curl -s -X GET "$API_BASE/orders/$BUY_ORDER_ID")
echo "Buy order details: $BUY_ORDER_DETAILS"

# Test 10: Get Sell Order Details
echo "10. Getting sell order details..."
SELL_ORDER_DETAILS=$(curl -s -X GET "$API_BASE/orders/$SELL_ORDER_ID")
echo "Sell order details: $SELL_ORDER_DETAILS"

# Test 11: Cancel Remaining Buy Order
echo "11. Cancelling remaining buy order..."
CANCEL_ORDER_RESPONSE=$(curl -s -X POST "$API_BASE/orders/$BUY_ORDER_ID/cancel" \
  -H "Content-Type: application/json" \
  -d '{
    "reason": "Market conditions changed"
  }')
echo "Buy order cancelled: $CANCEL_ORDER_RESPONSE"

# Test 12: Final Account Check
echo "12. Final account check..."
FINAL_ACCOUNT_DETAILS=$(curl -s -X GET "$API_BASE/accounts/ACC001")
echo "Final account details: $FINAL_ACCOUNT_DETAILS"

# Test 13: Health Check
echo "13. Health check..."
HEALTH_RESPONSE=$(curl -s -X GET "http://localhost:8080/health")
echo "Health check: $HEALTH_RESPONSE"

echo "=== API Testing Complete ==="