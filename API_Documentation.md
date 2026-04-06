# Finance Data Processing API Documentation

Base URL for all endpoints: `/api/v1`

## 1. Authentication Options

These endpoints are strictly public and do not require prior authorization.

### Register User
* **URL:** `/auth/register`
* **Method:** `POST`
* **Access Level:** Public
* **Body (JSON):**
    * `name` (string, required): User's full name.
    * `email` (string, required): User's email address.
    * `password` (string, required): User's password.
    * `code` (string, optional): A secret code to determine the assigned role upon registration (assigns "ADMIN" or "ANALYST" if the code matches system configuration; otherwise assigns "VIEWER").

### Login User
* **URL:** `/auth/login`
* **Method:** `POST`
* **Access Level:** Public
* **Body (JSON):**
    * `email` (string, required): User's registered email.
    * `password` (string, required): User's password.
* **Returns:** JSON containing an `access_token` and basic user info. It also sets a `refresh_token` in cookies via HTTP-only.

### Refresh Token
* **URL:** `/auth/refresh`
* **Method:** `GET`
* **Access Level:** Public (Requires valid `refresh_token` cookie)
* **Cookies:** 
    * `refresh_token`: The token provided during login.
* **Returns:** A new JSON `access_token`.

---

## 2. Dashboard Endpoints

These endpoints are used for high-level aggregated data for dashboards.
* **Requires Authentication:** Yes 
* **Allowed Roles:** ADMIN, ANALYST, VIEWER

### Get Overall Summary
* **URL:** `/dashboard/summary`
* **Method:** `GET`
* **Returns:** `total_income`, `total_expense`, and `net_balance`.

### Get Category Totals
* **URL:** `/dashboard/categories`
* **Method:** `GET`
* **Returns:** Array of totals grouped by individual categories.

### Get Financial Trends
* **URL:** `/dashboard/trends`
* **Method:** `GET`
* **Query Parameters:**
    * `period` (string, optional): Defaults to "month".
    * `startDate` (string, optional): Format `YYYY-MM-DD`. Defaults to 6 months ago.
    * `endDate` (string, optional): Format `YYYY-MM-DD`. Defaults to current date.
* **Returns:** Array of grouped financial trends specifying `period_date`, `total_income`, and `total_expense`.

---

## 3. Financial Records Management

These endpoints enable management and review of financial records.

### Fetch Financial Records
* **URL:** `/records/`
* **Method:** `GET`
* **Access Level:** ADMIN, ANALYST
* **Query Parameters:**
    * `type` (string, optional): Filter by "INCOME" or "EXPENSE".
    * `category` (string, optional): Filter by specific category.
    * `startDate` (string, optional): Format "YYYY-MM-DD".
    * `cursorDate` (string, optional): Format valid ISO8601 string for cursor pagination.
    * `cursorId` (string, optional): UUID format cursor.
    * `limit` (integer, optional): For dictating the number of paginated results returned.
* **Returns:** Paginated lists of records plus cursors (`next_cursor_date`, `next_cursor_id`).

### Fetch Specific Record
* **URL:** `/records/:id`
* **Method:** `GET`
* **Access Level:** ADMIN, ANALYST
* **Path Parameters:**
    * `id`: Standard UUID of the record.

### Create Financial Record
* **URL:** `/records/`
* **Method:** `POST`
* **Access Level:** ADMIN
* **Body (JSON):**
    * `amount` (float, required): Values > 0.
    * `type` (string, required): "INCOME" or "EXPENSE" strictly.
    * `category` (string, required): Record classification.
    * `record_date` (string, required): Fully formatted ISO8601 (e.g. `2006-01-02T15:04:05Z07:00`).
    * `notes` (string, optional): Any supplementary observation.

### Update Financial Record
* **URL:** `/records/:id`
* **Method:** `PATCH`
* **Access Level:** ADMIN
* **Path Parameters:**
    * `id`: UUID of the record being edited.
* **Body (JSON):** *(Only include fields to update)*
    * `amount` (float, optional): Values > 0.
    * `type` (string, optional): "INCOME" or "EXPENSE".
    * `category` (string, optional)
    * `record_date` (string, optional): Fully formatted ISO8601.
    * `notes` (string, optional)

### Delete Financial Record
* **URL:** `/records/:id`
* **Method:** `DELETE`
* **Access Level:** ADMIN
* **Path Parameters:**
    * `id`: UUID of the record. Performs soft delete internally.

---

## 4. User System Management

Primarily allows the ADMIN to have control over other accounts.

### Get All Users
* **URL:** `/users/`
* **Method:** `GET`
* **Access Level:** ADMIN
* **Query Parameters:**
    * `role` (string, optional): To fetch users assigned a particular role.
    * `startDate` (string, optional): Format "YYYY-MM-DD".
    * `cursorDate` (string, optional): Format valid ISO8601.
    * `cursorId` (string, optional): Format UUID.
    * `limit` (integer, optional)
* **Returns:** Paginated lists of users along with subsequent cursors.

### Update User Activation Status
* **URL:** `/users/:id/status`
* **Method:** `PATCH`
* **Access Level:** ADMIN
* **Path Parameters:**
    * `id`: UUID of the related user.
* **Body (JSON):**
    * `is_active` (boolean, required): `true` to enable or `false` to disable.

### Update User Assigned Role
* **URL:** `/users/:id/role`
* **Method:** `PATCH`
* **Access Level:** ADMIN
* **Path Parameters:**
    * `id`: UUID of the attached user account.
* **Body (JSON):**
    * `role` (string, required): Select "ADMIN", "ANALYST", or "VIEWER".
