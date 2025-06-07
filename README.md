# Personal Financial Control API

This is a REST API for personal financial control, built with Golang, using a hexagonal architecture.

## Features

- Create bank accounts
- Post debit or credit transactions to accounts
- Transfer funds between accounts
- Get bank statements (JSON and CSV formats)
- Get consolidated statements for all accounts (JSON and CSV formats)
- Prometheus metrics endpoint for observability (`/metrics`)

## Project Structure

The project follows a hexagonal architecture:

- `cmd/api`: Main application entry point.
- `internal/core`: Contains the core business logic and domain entities.
  - `domain`: Defines the core structs (`Account`, `Transaction`).
  - `ports`: Defines interfaces for repositories.
  - `services`: Implements the core business logic (`AccountServiceImpl`).
- `internal/adapters`: Contains adapters for external concerns.
  - `http`: Implements REST API handlers and routing (using Gorilla Mux).
  - `persistence`: Implements data persistence (currently in-memory).
  - `metrics`: Implements Prometheus metrics.
- `pkg`: (Currently unused) Intended for shared utility libraries.

## Prerequisites

- Go (version 1.18 or higher recommended)

## Build and Run

1.  **Clone the repository:**
    ```bash
    git clone <repository-url>
    cd financial-control
    ```
    (Replace `<repository-url>` with the actual URL of this repository)

2.  **Download dependencies:**
    ```bash
    go mod tidy
    ```

3.  **Build the application:**
    ```bash
    go build -o financial-api cmd/api/main.go
    ```

4.  **Run the application:**
    ```bash
    ./financial-api
    ```
    The server will start on port `8080` by default.

## API Endpoints

All request and response bodies are in JSON format unless otherwise specified.

### Accounts

-   **Create Account**
    -   `POST /accounts`
    -   Request Body: `{"name": "My Bank Account"}`
    -   Success Response (201 Created): `{"id": "uuid", "name": "My Bank Account", "balance": 0}`
-   **Post Transaction**
    -   `POST /accounts/{id}/transactions` (replace `{id}` with account ID)
    -   Request Body: `{"type": "credit", "amount": 100.50, "description": "Salary deposit"}`
        -   `type` can be `"credit"` or `"debit"`
    -   Success Response (201 Created): `{"id": "uuid", "account_id": "uuid", "type": "credit", "amount": 100.50, "timestamp": "...", "description": "Salary deposit"}`
-   **Get Account Statement (JSON)**
    -   `GET /accounts/{id}/statement`
    -   Success Response (200 OK): `[{"id": "...", "type": "...", ...}]` (Array of transactions)
-   **Get Account Statement (CSV)**
    -   `GET /accounts/{id}/statement/csv`
    -   Success Response (200 OK): CSV data with transaction details.

### Transfers

-   **Transfer Funds**
    -   `POST /transfers`
    -   Request Body: `{"from_account_id": "uuid1", "to_account_id": "uuid2", "amount": 50.00, "description": "Payment for services"}`
    -   Success Response (204 No Content)

### Consolidated Statements

-   **Get Consolidated Statement (JSON)**
    -   `GET /statements/consolidated`
    -   Success Response (200 OK): `[{"id": "...", "type": "...", ...}]` (Array of all transactions)
-   **Get Consolidated Statement (CSV)**
    -   `GET /statements/consolidated/csv`
    -   Success Response (200 OK): CSV data with all transactions.

### Metrics

-   **Prometheus Metrics**
    -   `GET /metrics`
    -   Exposes application metrics in Prometheus format.

## Error Handling

-   Standard HTTP error codes are used (e.g., 400 Bad Request, 404 Not Found, 500 Internal Server Error).
-   Error responses are in JSON: `{"error": "Error message details"}`
