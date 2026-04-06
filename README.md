# Finance Data Processing and Access Control Backend

A robust, high-performance backend system built for a finance dashboard application. This project manages financial records, role-based access control (RBAC), and analytics data aggregation. It is engineered using idiomatic Go practices, focusing on performance, scalability, and security.

---

## 🚀 Key Features

* **Role-Based Access Control (RBAC):** Strict access levels dictating system behaviors:
    * `ADMIN`: Full CRUD capabilities over users and financial records.
    * `ANALYST`: Read-only access to specific records and dashboard aggregations.
    * `VIEWER`: Restricted access strictly to high-level dashboard summaries.
* **Stateless Authentication Engine:** High-performance JWT (`golang-jwt`) mechanism paired with HttpOnly cookies for refresh tokens. 
* **Redis Caching layer:** Intelligent caching logic in custom authentication middlewares reduces database load by validating `Bearer` tokens efficiently against Redis.
* **High-Performance Database Queries:** Native PostgreSQL queries (using `pgx/v5`) bypassing heavy ORMs. Features highly optimized **Keyset (Cursor) Pagination** for massive dataset traversal and `DATE_TRUNC` logic for analytical trends processing.
* **Data Resilience & Integrity:** Implements soft-deletion toggles (`is_deleted = false`) to ensure data is retained for auditing without cluttering user queries.
* **Struct-Based Security Validation:** Adopts strict Gin data binding on isolated `*IN` and `*OUT` schemas using pointers to effectively handle partial JSON updates (PATCH constraints).

---

## 🛠️ Technology Stack

* **Language:** Go (1.25.4)
* **Web Framework:** [Gin](https://github.com/gin-gonic/gin)
* **Database:** PostgreSQL (using `github.com/jackc/pgx/v5` connection pool)
* **Caching:** Redis (`github.com/redis/go-redis/v9`)
* **Authentication:** JWT (`token` & `refresh` workflows)
* **Encryption:** `bcrypt` for password hashing

---

## 🗂️ Project Structure

The codebase is organized adhering to the **Separation of Concerns** principle:

```text
.
├── cmd/
│   └── myApp/
│       └── main.go              # Entry point. Connects DB, Redis, Middlewares, and Router.
├── internals/
│   ├── auth/                    # JWT processing, encoding, and generation services.
│   ├── database/                # Highly optimized raw PostgreSQL queries (CRUD, Pagination, Analytics).
│   ├── handlers/                # HTTP layer formatting context logic and JSON communication.
│   ├── middlewares/             # Request interceptors (Auth caching, RBAC validation).
│   ├── redis/                   # Cache configurations and wrappers.
│   ├── routes/                  # API Path definitions and router grouping.
│   ├── schemas/                 # Strict definitions for Requests (IN) and Responses (OUT).
│   └── security/                # Utilities for bcrypt password hashing & verification.
├── API_Documentation.md         # Detailed exhaustive API specification file.
├── application_summary.md       # High-level architecture and system breakdown.
├── database_schema.txt          # SQL Schema setup instructions.
├── go.mod                       # Core Go dependencies.
└── .env                         # Environment configurations.
```

---

## ⚙️ Initial Setup & Installation

### Prerequisites
* Go 1.25+
* PostgreSQL Server
* Redis Server

### Steps to Run

1. **Clone the repository:**
   ```bash
   git clone <your-github-repo-link>
   cd Zorvyn_Assignment
   ```

2. **Configure Environment Variables:**
   A `.env` file should be present at the root, mapping your database and configuration contexts:
   ```env
   # PostgreSQL Configuration
   POSTGRES_USER=your_db_user
   POSTGRES_PASSWORD=your_db_pass
   POSTGRES_HOST=localhost:5432
   POSTGRES_DB=your_database_name

   # Redis Configuration
   REDIS_URL=redis://localhost:6379/0

   # Security & Roles Configuration
   JWT_SECRET=super_secret_jwt_key
   ADMIN_CODE=secret_admin_invite_code
   ANALYST_CODE=secret_analyst_invite_code
   ```

3. **Install Dependencies:**
   ```bash
   go mod download
   ```

4. **Initialize Database:**
   Use the commands inside `database_schema.txt` to scaffold your PostgreSQL schema locally before running the server.

5. **Start the Application:**
   ```bash
   go run cmd/myApp/main.go
   ```
   > The server will start on port `8080` (e.g., `http://localhost:8080`).

---

## 📖 Endpoints & Documentation

All API Endpoints operate under the `http://localhost:8080/api/v1` prefix. 
For an absolute and exhaustive exploration of endpoints—including all Query parameters, Body JSON specs, and Return types—please refer directly to the **[`API_Documentation.md`](./API_Documentation.md)** file generated in the working directory.

### Quick Route Summary:
* `/auth/...` - Register (`POST`), Login (`POST`), Refresh (`GET`)
* `/dashboard/...` - Summary (`GET`), Categories (`GET`), Trends (`GET`) [ADMIN, ANALYST, VIEWER]
* `/records/...` - View (`GET`), Create (`POST`), Update (`PATCH`), Delete (`DELETE`) [ADMIN, ANALYST]
* `/users/...` - View List (`GET`), Update Role/Status (`PATCH`) [ADMIN strictly]
