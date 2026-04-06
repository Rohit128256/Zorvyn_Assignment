# Finance Dashboard Backend: Application Summary

This document provides a high-level technical summary of the Finance Data Processing and Access Control Backend. The architecture is engineered for performance, security, and extensibility, using idiomatic Go practices.

---

## 🏗️ Core Technology Stack

- **Language:** Go (1.25.4)
- **Web Framework:** [Gin](https://github.com/gin-gonic/gin) - Chosen for its high performance and robust routing capabilities.
- **Database:** PostgreSQL via `pgx/v5` - Direct raw queries are employed over an ORM for maximum control, speed, and efficiency.
- **Caching:** Redis (`go-redis/v9`) - Used effectively to minimize database hits during authentication.
- **Environment Management:** `godotenv` - For parsing configurations securely.

---

## 🔒 Authentication & Security Architecture

The application adopts a stateless, token-based security architecture designed to prevent unauthorized access while maintaining a rapid response rate:

1. **JWT & Token Mechanics:** 
   - Uses robust JWT (`golang-jwt/jwt/v5`) implementations.
   - Provides an `access_token` in the JSON response payload and securely injects a `refresh_token` as an **HttpOnly Cookie** to protect against XSS attacks.
2. **Password Cryptography:** 
   - Employs `bcrypt` (via `golang.org/x/crypto`) to salt and hash all user passwords prior to persistence.
3. **Optimized Auth Middleware:** 
   - Every protected route passes through a custom `AuthMiddleware`.
   - **Redis Caching:** Validates `Bearer` tokens by aggressively checking Redis first. If the user payload is cached and active, it proceeds without touching PostgreSQL.
   - **Background Cache Population:** Cache misses query the database, then intelligently dispatch a non-blocking background goroutine to update Redis.

---

## 🛡️ Role-Based Access Control (RBAC)

Access control operates strictly on a customizable middleware: `RequireRole(allowedRoles...)`.

- **Hierarchical Implementation:** Different dashboard and data routes are protected through explicit middleware mappings directly inside the Gin router group configurations.
- **Defined Roles:**
  - `ADMIN`: Complete CRUD control over Users and Financial Records.
  - `ANALYST`: Permitted to Read (GET) aggregated data and explicit financial records.
  - `VIEWER`: Strictly limited to high-level Dashboard summaries and generalized trends.

---

## 💾 Database Design & Optimization Strategies

Storage relies purely on PostgreSQL with highly optimized access patterns implemented throughout the `database` logic package:

- **Soft Deletion:** Deleting records operates safely by toggling an `is_deleted` boolean. Data is never permanently dropped, allowing data-retention and audit logs natively.
- **Keyset (Cursor) Pagination:** Instead of slow `OFFSET`-based pagination, `GET` lists utilize highly optimized `CursorDate` and `CursorID` tuples (Keyset Pagination) combined with `.IsZero()` date checks to scroll iteratively. 
- **Dynamic Filtering:** Record querying allows ad-hoc queries spanning different combinations of date filters, types (Income/Expense), and categories.
- **Graceful Error Handling:** Translates explicit PGX query codes (e.g., `23505` for Unique Violation) into standard idiomatic Go sentinel errors (`ErrEmailExists`).

---

## 📐 Application Architecture & Modularity

The application applies a strict **Separation of Concerns** using standard layered architecture:

- `cmd/myApp/main.go` - The entry point which wires the Router, Middlewares, Cache, and Database handlers via Dependency Injection.
- `internals/routes` - Registers and groups paths enforcing matching middleware constraints explicitly.
- `internals/handlers` - Manages JSON encoding/decoding and request logic.
- `internals/middlewares` - Reusable gin intercepters.
- `internals/database` - Encapsulates all query complexity away from business logic.
- `internals/schemas` - Implements exhaustive Request Input representations (`*IN`) and Response Views (`*OUT`) coupled with `binding` tags preventing invalid payloads.

---

## ✨ Features Highlight
- **Trends Engine (`DATE_TRUNC`):** Offloads complex monthly or weekly aggregation logic natively into SQL, reducing application layer memory overhead.
- **Context Value Passing:** The middleware safely maps logged-in user states into `gin.Context` (`c.Set("currentUser", ...)`) allowing handlers implicit awareness of the user orchestrating the request format securely.
- **Pointers for Partial Updates:** Exploits struct pointers natively in Update schemas to determine exactly which database columns require mutation instead of executing blind rewrites.
