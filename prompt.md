Write a fully functional Golang 1.23 stock trading system using Event Sourcing, Uber FX for dependency injection, and Docker/Docker-Compose for testing. The system should follow these specifications:

---

# 1. Domain and Orders
1. Define BuyOrder and SellOrder structs.
2. Each order creation must generate an Order event.
3. Each execution (partial or full) generates an Execution event.
4. Support multiple executions per order (1:N relationship).

# 2. Account Management
1. Track account cash balances and stock holdings per account number.
2. For BuyOrder:
   - Deduct cash from the account.
   - Record the deducted amount in a Margin table.
   - If the order is canceled, release the reserved margin.
3. For SellOrder:
   - Deduct stock quantity from holdings.
   - Record the reserved quantity in a ReservedStock table.
   - If the order is canceled, release the reserved stock.

# 3. Event Sourcing
1. Define domain events: OrderCreated, OrderCancelled, ExecutionCreated, MarginReserved, MarginReleased, StockReserved, StockReleased, etc.
2. Implement an Event Store interface for appending and retrieving events.
3. Implement an Event Bus for asynchronous event handling.
4. Implement Aggregates for Order and Account that apply events to reconstruct current state.
5. Implement replay logic to rebuild aggregate state.
6. Implement snapshot strategy for frequently accessed aggregates.

# 4. Technical Requirements
1. Use Go 1.23 and Uber FX for dependency injection.
2. Provide proper folder structure and file names.
3. Include database schema in SQL.
4. Use Docker and Docker-Compose to run the system and database for testing.
5. Provide environment variable names and default values.
6. Ensure proper error handling and messages for all operations.
7. Demonstrate order creation, execution (full and partial), cancellation, and account updates in a main function or API endpoints.
8. Include transaction handling and data validation rules.

# 5. API
1. Provide HTTP REST endpoints with clear URLs and JSON request/response formats.
2. Each API should include:
   - Step-by-step processing logic
   - Error handling for invalid requests, insufficient balance/stock, or other edge cases

# 6. Testing and Execution
1. Docker-Compose should spin up all required services.
2. Include instructions to build and run the system.
3. Include sample tests or scripts to verify functionality.

# 7. Documentation
1. Generate README.md with:
   - Setup instructions
   - API usage
   - Event sourcing explanation
   - Testing instructions
2. Include comments in code explaining each major step and design choice.

# 8. Common Pitfall Prevention
1. Prevent module duplication issues.
2. Ensure CGO settings are correct.
3. Specify database migration paths.
4. Prevent compile-time and runtime errors by including all required imports and dependency versions.

---

Output: Fully functional Golang project with proper folder structure, main.go, event definitions, aggregates, event store, event bus, API endpoints, Docker/Docker-Compose configuration, SQL schemas, and README.md.

