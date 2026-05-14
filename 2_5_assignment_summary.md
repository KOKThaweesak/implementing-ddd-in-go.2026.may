# Session 2.5 Assignment Summary

## Feature: Additional 5% Fee for 3+ Deliveries in the Same Month

### Domain Knowledge

> When a person drops garbage **3 or more times in 1 month**, an additional fee of **5%** is added to the total price, starting from the **3rd visit** in that month. The next month, the counter **resets**.

---

## DDD Concepts Applied

```mermaid
mindmap
  root((DDD in Session 2.5))
    Entity
      DroppedVisitTracker
        Has identity: personID
        Mutable state: droppedCountByMonth
        Behavior: RecordDroppedVisit
        Behavior: ShouldApplyAdditionalFee
    Value Object
      Price
        Immutable
        ApplySurcharge returns new Price
      Visit
        Carries visitDate
        No identity of its own
    Repository
      DroppedVisitTrackingRepository
        Interface defined in domain
        Impl detail hidden from domain
      InMemoryDroppedVisitTrackingRepository
        Infrastructure concern
        Reset per scenario
    Aggregate / Bounded Context
      pricecalculation
        Owns all domain logic
        No IO allowed inside
    Application Service / Use Case
      Context
        Orchestrates domain
        Resets state per scenario
      CalculatePriceWithAdditionalFee
        Calls domain only
        Pure coordination
```

### DDD Building Blocks Used

| DDD Concept | Implementation | File |
|---|---|---|
| **Entity** | `DroppedVisitTracker` — has identity (`personID`), mutable state (monthly counts), lifecycle | `domain/dropped_visit_tracker.go` |
| **Value Object** | `Price` — immutable, `ApplySurcharge()` returns a new `Price` | `domain/price.go` |
| **Value Object** | `Visit` — carries data (fractions, date, visitor) with no identity of its own | `pricecalculation/visit.go` |
| **Repository Interface** | `DroppedVisitTrackingRepository` — defined inside the domain, no IO | `domain/dropped_visit_tracking_repository.go` |
| **Repository Impl** | `InMemoryDroppedVisitTrackingRepository` — infrastructure detail, hidden from domain | `domain/in_memory_dropped_visit_tracking_repository.go` |
| **Application Service** | `Context` — orchestrates domain calls, resets state per scenario | `pricecalculation/context.go` |
| **Pure Domain Logic** | `CalculatePriceWithAdditionalFee()` — no IO, calls domain only | `pricecalculation/pricecalculation.go` |

### Layer Diagram

```mermaid
flowchart TB
    subgraph Infrastructure["Infrastructure Layer"]
        HTTP["HTTP Handler\nhandler/calculate_price.go"]
        InMemRepo["InMemoryDropped\nVisitTrackingRepository"]
    end

    subgraph Application["Application Layer"]
        Ctx["Context\n- RecordDroppedVisit()\n- ShouldApplyAdditionalFee()\n- Initialize() → Reset state"]
        CalcFn["CalculatePrice\nWithAdditionalFee()"]
    end

    subgraph Domain["Domain Layer (Pure — No IO)"]
        Tracker["DroppedVisitTracker\n[Entity]\n- personID\n- droppedCountByMonth\n- ShouldApplyAdditionalFee()"]
        Price["Price\n[Value Object]\n- ApplySurcharge(5%)"]
        Visit["Visit\n[Value Object]\n- visitDate\n- droppedFractions"]
        RepoInterface["DroppedVisitTracking\nRepository\n[Interface]"]
    end

    HTTP --> Ctx
    HTTP --> CalcFn
    Ctx --> RepoInterface
    InMemRepo -.->|implements| RepoInterface
    InMemRepo --> Tracker
    CalcFn --> Tracker
    CalcFn --> Price
    CalcFn --> Visit

    style Domain fill:#d4edda,stroke:#28a745
    style Application fill:#d1ecf1,stroke:#17a2b8
    style Infrastructure fill:#fff3cd,stroke:#ffc107
```

### Key DDD Principles Applied

1. **Domain is Pure (No IO)**  
   All business rules live in `pricecalculation/domain/`. No HTTP, no database, no logging inside domain objects.

2. **Repository Pattern**  
   The domain defines *what it needs* (`DroppedVisitTrackingRepository` interface). The infrastructure provides *how it's stored* (`InMemoryDroppedVisitTrackingRepository`). The domain never knows the implementation.

3. **Entity vs Value Object**  
   - `DroppedVisitTracker` is an **Entity** because it has identity (`personID`) and mutable state that changes over time.  
   - `Price` and `Visit` are **Value Objects** — immutable, compared by value, no lifecycle of their own.

4. **Context as Application Service**  
   `Context` resets all state on `Initialize()` (new scenario = clean slate). This is the application layer orchestrating domain objects without containing business rules itself.

5. **Ubiquitous Language**  
   Method names reflect the domain language: `RecordDroppedVisit`, `ShouldApplyAdditionalFee`, `ApplySurcharge`, `DroppedVisitTracker` — all terms a domain expert would recognize.

---


## Architecture Overview

```mermaid
flowchart TD
    Client["HTTP Client\n(POST /calculate-price)"] --> Handler["CalculatePrice Handler\nhandler/calculate_price.go"]
    Handler --> Context["pricecalculation.Context\ncontext.go"]
    Handler --> CalcFn["CalculatePriceWith\nAdditionalFee()\npricecalculation.go"]
    Context --> Repo["DroppedVisitTracking\nRepository (interface)\ndomain/dropped_visit_tracking_repository.go"]
    Repo --> InMemRepo["InMemoryDroppedVisit\nTrackingRepository\ndomain/in_memory_...go"]
    InMemRepo --> Tracker["DroppedVisitTracker\n(per person)\ndomain/dropped_visit_tracker.go"]
    Tracker --> FeeCheck{3+ drops\nin same month?}
    FeeCheck -- Yes --> Surcharge["Apply 5% Surcharge\nPrice.ApplySurcharge(5.0)"]
    FeeCheck -- No --> BasePrice["Use Base Price"]
    CalcFn --> BasePrice
    CalcFn --> Surcharge
    BasePrice --> Response["JSON Response\n{ price_amount, ... }"]
    Surcharge --> Response
```

---

## Implementation Phases

### Phase 1 — Domain Layer

**Goal:** Extend the domain with visit date tracking and a dropped visit tracker entity.

**Files changed:**
- `pricecalculation/visit.go` — Added `visitDate time.Time` field, `NewVisitWithDate()`, `VisitDate()`, `PersonID()` methods
- `pricecalculation/domain/dropped_visit_tracker.go` *(new)* — Entity tracking drop counts per month per person
- `pricecalculation/domain/dropped_visit_tracker_test.go` *(new)* — 8 unit tests

**Key logic in `DroppedVisitTracker`:**

```go
// Tracks drops per month using "YYYY-MM" key
func (t *DroppedVisitTracker) RecordDroppedVisit(visitDate time.Time)
func (t DroppedVisitTracker) ShouldApplyAdditionalFee(visitDate time.Time) bool
// Returns true when drop count >= 3 in the given month
```

---

### Phase 2 — Repository Pattern

**Goal:** Create an in-memory repository for managing visit trackers per scenario, resettable on new scenario start.

**Files changed:**
- `pricecalculation/domain/dropped_visit_tracking_repository.go` *(new)* — Repository interface
- `pricecalculation/domain/in_memory_dropped_visit_tracking_repository.go` *(new)* — In-memory implementation
- `pricecalculation/domain/in_memory_dropped_visit_tracking_repository_test.go` *(new)* — 5 unit tests
- `pricecalculation/context.go` — Added `DroppedVisitTrackingRepository` field, initialized in `NewContext()`, reset in `Initialize()`

**Repository interface:**

```go
type DroppedVisitTrackingRepository interface {
    GetOrCreateTracker(personID string) *DroppedVisitTracker
    Reset()
}
```

---

### Phase 3 — Context Management

**Goal:** Expose helper methods on `Context` so the rest of the system can record visits and check fee conditions without touching the repository directly.

**Files changed:**
- `pricecalculation/context.go` — Added `RecordDroppedVisit()` and `ShouldApplyAdditionalFee()` methods
- `pricecalculation/context_test.go` *(new)* — 5 unit tests covering reset, multi-person, multi-month scenarios

**Context API:**

```go
func (context *Context) RecordDroppedVisit(personID string, visitDate time.Time)
func (context *Context) ShouldApplyAdditionalFee(personID string, visitDate time.Time) bool
```

> `Initialize()` now calls `DroppedVisitTrackingRepository.Reset()` so every new scenario starts clean.

---

### Phase 4 — Price Calculation Integration

**Goal:** Wire the additional fee logic into the price calculation functions and HTTP handler.

**Files changed:**
- `pricecalculation/domain/price.go` — Added `ApplySurcharge(percentageIncrease float64) Price`
- `pricecalculation/domain/price_test.go` — Added 2 surcharge tests
- `pricecalculation/pricecalculation.go` — Added 2 new functions with fee logic
- `handler/calculate_price.go` — Parse `date` from request, use fee-aware calculation functions

**New calculation functions:**

```go
// Records the visit and applies 5% fee if 3+ drops in same month
func CalculatePriceWithAdditionalFee(visit Visit, ctx *Context, visitDate time.Time) CalculatedPrice
func CalculatePriceForVisitorCityWithAdditionalFee(visit Visit, ctx *Context, visitDate time.Time) CalculatedPrice
```

**Handler date parsing:**

```go
// Request now accepts "date" field in RFC3339 format
// e.g. "2024-05-15T00:00:00Z"
visitDate, _ := time.Parse(time.RFC3339, req.Date)
```

---

### Phase 5 — Integration & Scenario Tests

**Goal:** Validate the complete feature end-to-end using realistic multi-visit, multi-person, multi-month scenarios.

**Files changed:**
- `pricecalculation/pricecalculation_test.go` — Added 2 scenario tests

**Scenarios tested:**

```mermaid
sequenceDiagram
    participant P as Person (Squirrel Gus)
    participant S as System
    Note over P,S: Same month (May)
    P->>S: Visit 1 (15 kg green) → $1.50
    S-->>P: ✅ No extra fee
    P->>S: Visit 2 (20 kg green) → $2.00
    S-->>P: ✅ No extra fee
    P->>S: Visit 3 (10 kg green + 5 kg construction) → $1.75 base
    S-->>P: ⚠️ +5% fee applied → $1.8375
    Note over P,S: Next month (June)
    P->>S: Visit 4 → counter resets
    S-->>P: ✅ No extra fee
```

**Complex scenario:** Two persons (Squirrel Gus and Bald Eagle) tracked independently across May and June, each with their own drop counter resetting each month.

---

## Data Flow Summary

```mermaid
flowchart LR
    subgraph Request
        R1["POST /calculate-price\n{ person_id, date, dropped_fractions }"]
    end

    subgraph Handler
        H1["Parse date"]
        H2["Get visitor\nfrom context"]
    end

    subgraph Pricecalculation
        C1["RecordDroppedVisit\n(personID, date)"]
        C2["ShouldApplyAdditionalFee\n(personID, date)"]
        P1["Base price\ncalculation"]
        P2["+ 5% surcharge"]
    end

    subgraph Domain
        T1["DroppedVisitTracker\nmonth key: 'YYYY-MM'\ncount per person"]
    end

    R1 --> H1 --> H2 --> C1 --> T1
    T1 --> C2
    C2 -- No fee --> P1
    C2 -- Fee! --> P2
    P1 --> Response["JSON Response"]
    P2 --> Response
```

---

## File Map

| File | Role |
|------|------|
| `pricecalculation/domain/dropped_visit_tracker.go` | Entity: tracks drops per month per person |
| `pricecalculation/domain/dropped_visit_tracking_repository.go` | Interface: repository contract |
| `pricecalculation/domain/in_memory_dropped_visit_tracking_repository.go` | Impl: in-memory store, reset per scenario |
| `pricecalculation/domain/price.go` | Added `ApplySurcharge()` method |
| `pricecalculation/visit.go` | Extended with `visitDate` and helper methods |
| `pricecalculation/context.go` | Added `RecordDroppedVisit()`, `ShouldApplyAdditionalFee()`, auto-reset |
| `pricecalculation/pricecalculation.go` | New `CalculatePriceWithAdditionalFee()` functions |
| `handler/calculate_price.go` | Parses date, calls fee-aware calculation functions |

---

## Test Summary

| Phase | Tests Added | Description |
|-------|-------------|-------------|
| 1 | 8 | `DroppedVisitTracker` unit tests |
| 2 | 5 | `InMemoryDroppedVisitTrackingRepository` unit tests |
| 3 | 5 | `Context` helper method unit tests |
| 4 | 4 | `Price.ApplySurcharge` + fee calculation tests |
| 5 | 2 | Session 2.5 scenario tests (simple & complex) |
| **Total** | **24** | All green ✅ |
