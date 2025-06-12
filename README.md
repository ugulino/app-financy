# Personal Financial Control API

This is a REST API for personal financial control, built with Golang, using a hexagonal architecture.

## Architecture

### Hexagonal Architecture Overview

```mermaid
graph TB
    subgraph "External Layer"
        HTTP[HTTP Adapter]
        Metrics[Prometheus Metrics]
        Persistence[In-Memory Repository]
    end

    subgraph "Application Layer"
        Services[Account Service]
    end

    subgraph "Domain Layer"
        Domain[Domain Models]
        Ports[Ports/Interfaces]
    end

    HTTP --> Services
    Metrics --> Services
    Services --> Domain
    Services --> Ports
    Persistence --> Ports
```

### Sequence Diagram - Create Account

```mermaid
sequenceDiagram
    participant Client
    participant HTTP as HTTP Adapter
    participant Service as Account Service
    participant Repo as Account Repository
    participant Domain as Domain Model

    Client->>HTTP: POST /accounts
    HTTP->>Service: CreateAccount(name)
    Service->>Domain: Create Account
    Service->>Repo: Save(account)
    Repo-->>Service: Success
    Service-->>HTTP: Account
    HTTP-->>Client: 201 Created
```

### Sequence Diagram - Post Transaction

```mermaid
sequenceDiagram
    participant Client
    participant HTTP as HTTP Adapter
    participant Service as Account Service
    participant AccRepo as Account Repository
    participant TxRepo as Transaction Repository
    participant Domain as Domain Model

    Client->>HTTP: POST /accounts/{id}/transactions
    HTTP->>Service: PostTransaction(accountID, type, amount, desc)
    Service->>AccRepo: FindByID(accountID)
    AccRepo-->>Service: Account
    Service->>Domain: Create Transaction
    Service->>TxRepo: Save(transaction)
    Service->>AccRepo: Update(account)
    Service-->>HTTP: Transaction
    HTTP-->>Client: 201 Created
```

### Sequence Diagram - Transfer Funds

```mermaid
sequenceDiagram
    participant Client
    participant HTTP as HTTP Adapter
    participant Service as Account Service
    participant AccRepo as Account Repository
    participant TxRepo as Transaction Repository
    participant Domain as Domain Model

    Client->>HTTP: POST /transfers
    HTTP->>Service: TransferFunds(fromID, toID, amount, desc)
    Service->>AccRepo: FindByID(fromID)
    AccRepo-->>Service: From Account
    Service->>AccRepo: FindByID(toID)
    AccRepo-->>Service: To Account
    Service->>Domain: Create Debit Transaction
    Service->>Domain: Create Credit Transaction
    Service->>AccRepo: Update(fromAccount)
    Service->>AccRepo: Update(toAccount)
    Service->>TxRepo: Save(debitTx)
    Service->>TxRepo: Save(creditTx)
    Service-->>HTTP: Success
    HTTP-->>Client: 204 No Content
```

## Features

- Create bank accounts
- Post debit or credit transactions to accounts
- Transfer funds between accounts
- Get bank statements (JSON and CSV formats)
- Get consolidated statements for all accounts (JSON and CSV formats)
- Prometheus metrics endpoint for observability (`/metrics`)
- Swagger UI documentation (`/swagger/index.html`)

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
- `docs`: Contains Swagger documentation.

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

## API Documentation

The API documentation is available through Swagger UI at `http://localhost:8080/swagger/index.html` when the server is running.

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
