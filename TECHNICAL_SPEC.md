# Technical Specification

Project: `implementing-ddd-in-go`

This document is a formal architecture summary of the current repository state. It describes the runtime shape of the service, the current HTTP interface, the package boundaries, and the domain objects that already exist.

## 1. Scope

The repository is a workshop-style Go application for practicing tactical Domain-Driven Design. The current implementation is intentionally small and is centered on a single use case:

- expose a basic HTTP service,
- accept a price calculation request,
- map the request into a domain object,
- return a calculated price response.

The design is intentionally incomplete in a few areas so it can evolve over time.

## 2. Technology Stack

- Language: Go `1.26.1`
- HTTP: `net/http`
- Logging: `github.com/rs/zerolog`
- Configuration: `github.com/spf13/viper`
- Testing: `github.com/stretchr/testify`

## 3. Repository Layout

```text
cmd/
  main.go
  config/config.go
handler/
  handler.go
  status.go
  start_scenario.go
  calculate_price.go
pricecalculation/
  visit.go
  price.go
  currency.go
  pricecalculation.go
postman/
  run.sh
  run.ps1
  implementing-ddd.postman_collection.json
  local.postman_environment.json
```

## 4. System Overview

The application is a single-process HTTP server with a thin transport layer and a small domain package.

### 4.1 Context Diagram

```mermaid
flowchart LR
  User[API Client / Postman] --> HTTP[HTTP Server]
  HTTP --> Handlers[handler package]
  Handlers --> Domain[pricecalculation package]
  Domain --> Model1[Visit]
  Domain --> Model2[Price]
  Domain --> Model3[Currency]
  HTTP --> Config[cmd/config]
  HTTP --> Logger[zerolog]
```

### 4.2 Layered View

```mermaid
flowchart TB
  subgraph Entry["Process Entry"]
    Main["cmd/main.go"]
    Config["cmd/config.LoadConfig"]
  end

  subgraph Transport["Transport Layer"]
    H0["handler.Handler"]
    H1["Status"]
    H2["StartScenario"]
    H3["CalculatePrice"]
  end

  subgraph Domain["Domain Layer"]
    V["Visit"]
    P["Price"]
    C["Currency"]
    Calc["CalculatePrice"]
  end

  Main --> Config
  Main --> H0
  H0 --> H1
  H0 --> H2
  H0 --> H3
  H3 --> V
  H3 --> Calc
  Calc --> V
  P --- C
```

## 5. Bootstrap and Configuration

### 5.1 Startup Sequence

```mermaid
sequenceDiagram
  participant Main as cmd/main.go
  participant Conf as cmd/config.LoadConfig
  participant Log as zerolog
  participant Mux as http.ServeMux
  participant Srv as http.Server

  Main->>Conf: LoadConfig()
  Conf-->>Main: Config{ServerPort}
  Main->>Log: Create logger
  Main->>Mux: Register routes
  Main->>Srv: Build server
  Main->>Srv: ListenAndServe()
```

### 5.2 Entry Point

File: [cmd/main.go](/home/developer/work/implementing-ddd-in-go.2026.may/cmd/main.go)

Behavior:

- Loads configuration.
- Creates a structured logger.
- Instantiates the HTTP handlers.
- Registers three routes:
  - `GET /`
  - `POST /startScenario`
  - `POST /calculatePrice`
- Starts the HTTP server.

### 5.3 Configuration Loading

File: [cmd/config/config.go](/home/developer/work/implementing-ddd-in-go.2026.may/cmd/config/config.go)

Behavior:

- Uses `.env` as the config source.
- Sets `PORT=8080` as the default.
- Returns the server bind address as `:<port>`.

Operational constraints:

- Startup fails if `.env` cannot be read.
- The loader does not currently merge OS environment variables outside the `.env` file.

## 6. HTTP Interface

### 6.1 Endpoint Summary

| Method | Path | Purpose | Response |
| --- | --- | --- | --- |
| `GET` | `/` | Liveness/status probe | `{"status":"ok"}` |
| `POST` | `/startScenario` | Scenario placeholder | `{}` |
| `POST` | `/calculatePrice` | Calculate and return a price | Calculated price JSON |

### 6.2 `GET /`

File: [handler/status.go](/home/developer/work/implementing-ddd-in-go.2026.may/handler/status.go)

Behavior:

- Logs the request.
- Returns `200 OK`.
- Writes `{"status":"ok"}` as JSON.

### 6.3 `POST /startScenario`

File: [handler/start_scenario.go](/home/developer/work/implementing-ddd-in-go.2026.may/handler/start_scenario.go)

Behavior:

- Logs the request.
- Returns `200 OK`.
- Writes `{}` as JSON.

This endpoint is currently a placeholder for a future application scenario.

### 6.4 `POST /calculatePrice`

File: [handler/calculate_price.go](/home/developer/work/implementing-ddd-in-go.2026.may/handler/calculate_price.go)

Request payload:

```json
{
  "person_id": "Bald Eagle",
  "visit_id": "1",
  "date": "2023-07-23",
  "dropped_fractions": [
    {
      "amount_dropped": 15,
      "fraction_type": "Green waste"
    },
    {
      "amount_dropped": 39,
      "fraction_type": "Construction waste"
    }
  ]
}
```

Implemented request shape:

- `person_id` string
- `visit_id` string
- `date` string
- `dropped_fractions` array
  - `amount_dropped` int
  - `fraction_type` string

Response payload:

```json
{
  "person_id": "Bald Eagle",
  "visit_id": "1",
  "price_amount": 1,
  "price_currency": "USD"
}
```

### 6.5 Request Processing Flow

```mermaid
sequenceDiagram
  participant Client as HTTP Client
  participant Handler as CalculatePrice Handler
  participant Domain as pricecalculation package

  Client->>Handler: POST /calculatePrice
  Handler->>Handler: Decode JSON request
  Handler->>Domain: NewVisit(person_id, visit_id)
  Handler->>Domain: CalculatePrice(visit)
  Domain-->>Handler: CalculatedPrice
  Handler->>Handler: Marshal JSON response
  Handler-->>Client: 200 OK + calculated price
```

Important detail:

- The handler accepts `date` and `dropped_fractions`, but the current domain logic does not use them.
- The returned price is currently constant.

## 7. Domain Model

The `pricecalculation` package is the current domain boundary.

### 7.1 Domain Diagram

```mermaid
classDiagram
  class Visit {
    -personID string
    -visitID string
  }

  class Currency {
    -value string
    +Equals(other Currency) bool
  }

  class Price {
    -amount float64
    -currency Currency
    +Amount() float64
    +Currency() Currency
    +Add(other Price) (Price, error)
    +Equals(other Price) bool
  }

  class CalculatedPrice {
    +PersonID string
    +VisitID string
    +PriceAmount float64
    +PriceCurrency string
  }

  Visit --> CalculatedPrice
  Price --> Currency
```

### 7.2 `Visit`

File: [pricecalculation/visit.go](/home/developer/work/implementing-ddd-in-go.2026.may/pricecalculation/visit.go)

Purpose:

- Represents the visit identifier pair used by the pricing use case.

Behavior:

- `NewVisit(personID, visitID string) Visit`

Notes:

- Fields are private.
- There is no behavior beyond construction yet.

### 7.3 `Currency`

File: [pricecalculation/currency.go](/home/developer/work/implementing-ddd-in-go.2026.may/pricecalculation/currency.go)

Purpose:

- Encapsulates supported currency values.

Behavior:

- `NewCurrency(value string) (Currency, error)`
- `Equals(other Currency) bool`

Rules:

- Only `USD` is supported today.
- Construction fails for any unsupported value.

### 7.4 `Price`

File: [pricecalculation/price.go](/home/developer/work/implementing-ddd-in-go.2026.may/pricecalculation/price.go)

Purpose:

- Models a monetary amount with an associated currency.

Behavior:

- `NewPrice(amount float64, currency Currency) Price`
- `Amount() float64`
- `Currency() Currency`
- `Add(other Price) (Price, error)`
- `Equals(other Price) bool`

Rules:

- Addition requires identical currencies.
- Equality requires both amount and currency to match.

### 7.5 `CalculatedPrice`

File: [pricecalculation/pricecalculation.go](/home/developer/work/implementing-ddd-in-go.2026.may/pricecalculation/pricecalculation.go)

Purpose:

- Represents the response shape returned from the pricing use case.

Behavior:

- `CalculatePrice(visit Visit) CalculatedPrice`

Current implementation:

- Echoes the visit identifiers.
- Returns `PriceAmount = 1`.
- Returns `PriceCurrency = "USD"`.

This function is currently a stub and does not yet implement pricing rules.

## 8. Package Dependency View

```mermaid
flowchart LR
  MainPkg["cmd/main.go"] --> ConfigPkg["cmd/config"]
  MainPkg --> HandlerPkg["handler"]
  HandlerPkg --> DomainPkg["pricecalculation"]
  DomainPkg --> VisitFile["visit.go"]
  DomainPkg --> PriceFile["price.go"]
  DomainPkg --> CurrencyFile["currency.go"]
  DomainPkg --> CalcFile["pricecalculation.go"]
```

Dependency notes:

- `cmd/main.go` is the composition root.
- `handler` depends on `pricecalculation`.
- The domain package does not depend on the HTTP layer.
- This is the correct direction for a DDD-oriented design.

## 9. Current DDD Maturity

### 9.1 What is already in place

- A clear domain package exists.
- Value objects are modeled explicitly.
- The transport layer is separated from domain code.
- The HTTP handler translates request data into a domain call.

### 9.2 What is still missing

- Real pricing rules.
- Use-case orchestration or application services.
- Persistence boundaries or repositories.
- Domain events.
- Validation beyond JSON decoding.
- Rich scenario handling in `/startScenario`.

## 10. Test Coverage

Current tests focus on the transport layer:

- `GET /` returns `200 OK` and `{"status":"ok"}`
- `POST /startScenario` returns `200 OK` and `{}`
- `POST /calculatePrice` returns a response containing the request identifiers and a USD price

Domain tests exist but are mostly skipped:

- `pricecalculation/price_test.go`
- `pricecalculation/currency_test.go`

The current test suite therefore documents the happy path more than the business rules.

## 11. Risks and Constraints

1. Startup depends on `.env` being available.
2. Pricing logic is still constant.
3. `date` and `dropped_fractions` are not used yet.
4. The domain model is not yet complete enough to support real pricing scenarios.
5. A clean environment may need network access to resolve Go modules for tests.

## 12. Recommended Next Steps

If this repository continues as a DDD workshop, the next useful additions are:

- Add an application service for the calculate-price use case.
- Introduce domain objects for dropped fractions and pricing rules.
- Move request mapping into a dedicated adapter.
- Replace the stubbed `CalculatePrice` implementation with actual behavior.
- Expand domain tests to describe business rules.
- Add one more diagram layer once persistence or external integrations are introduced.
