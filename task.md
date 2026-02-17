Based on the requirements in the attached PDF, here is a detailed **Technical Specification (Tech Spec)** and **Implementation Plan** for the Junior Golang Developer test task.

### **1. Project Overview**

* 
**Goal:** Build a RESTful API service to aggregate and manage user online subscriptions.


* 
**Core Stack:** Golang, PostgreSQL, Docker.


* 
**Deliverables:** GitHub repository with code, migrations, Swagger docs, and Docker Compose setup.



---

### **2. Database Schema Design (PostgreSQL)**

You need a single table to store subscriptions. The ID must be a UUID.

**Table:** `subscriptions`

| Column Name | Data Type | Constraints | Description |
| --- | --- | --- | --- |
| `id` | `UUID` | `PRIMARY KEY`, `DEFAULT gen_random_uuid()` | Unique record ID |
| `user_id` | `UUID` | `NOT NULL`, `INDEX` | User ID 

 |
| `service_name` | `VARCHAR(255)` | `NOT NULL` | Name of the service (e.g., Netflix) 

 |
| `price` | `INTEGER` | `NOT NULL`, `CHECK (price >= 0)` | Cost in rubles (no kopecks) 

 |
| `start_date` | `DATE` | `NOT NULL` | Start of subscription 

 |
| `end_date` | `DATE` | `NULL` | Optional end date 

 |

* 
**Indexes:** Create an index on `user_id` and `service_name` to optimize the "Total Cost" query.



---

### **3. API Specification (REST Interface)**

#### A. 

Subscription Management (CRUDL) 

* **Create Subscription**
* `POST /api/v1/subscriptions`
* 
**Body:** `{"service_name": "Yandex", "price": 400, "user_id": "uuid...", "start_date": "07-2025"}` 


* *Note:* Parse "07-2025" to a generic date format (e.g., 2025-07-01).


* **Get Subscription (Read)**
* `GET /api/v1/subscriptions/{id}`


* **List Subscriptions (List)**
* `GET /api/v1/subscriptions`
* *Recommended:* Add pagination (limit/offset) even if not explicitly asked, it's good practice.


* **Update Subscription (Update)**
* `PUT /api/v1/subscriptions/{id}`


* **Delete Subscription (Delete)**
* `DELETE /api/v1/subscriptions/{id}`



#### B. 

Aggregation (Business Logic) 

* **Calculate Total Cost**
* `GET /api/v1/subscriptions/total`
* **Query Params:**
* `user_id` (required): Filter by user.
* `period_start` (required): Start of calculation period.
* `period_end` (required): End of calculation period.
* 
`service_name` (optional): Filter by specific service.




* **Response:** `{"user_id": "...", "total_spent": 1200, "currency": "RUB"}`



---

### **4. Technical Implementation Details**

**Configuration** 

* Use a `config.yaml` or `.env` file to manage:
* Server Port (e.g., 8080)
* Database URL (DSN)
* Log Level (Debug/Info)



**Logging** 

* Implement structured logging (JSON format recommended) using a library like `slog` (standard lib in Go 1.21+) or `zap`.
* **Requirement:** Cover the code with logs. Log every incoming request (Middleware) and any database errors.

**Documentation** 

* Use **Swagger (OpenAPI)**.
* *Tooling:* You can use `swaggo/swag` to generate docs from code comments automatically.

**Dockerization** 

* **Dockerfile:** Multi-stage build (Build stage -> Run stage with `scratch` or `alpine`) to keep the image small.
* **docker-compose.yml:**
* Service 1: `app` (Your Go service)
* Service 2: `postgres` (The database)
* Ensure the `app` waits for `postgres` to be ready (use `depends_on` with health checks).



---

### **5. Execution Checklist**

1. **Init Project:**
* `go mod init subscription-service`
* Set up folder structure: `cmd/`, `internal/`, `pkg/`, `migrations/`.


2. **Database Setup:**
* Write SQL migration files (e.g., `000001_create_subscriptions_table.up.sql`).


* Choose a migration tool (e.g., `golang-migrate` or `goose`).


3. **Core Logic (Domain):**
* Define the `Subscription` struct.
* Implement the date parsing logic (MM-YYYY -> Date object).


4. **Storage Layer:**
* Implement CRUD methods using `database/sql` or `pgx`.
* Write the SQL query for "Total Cost". *Tip: This is likely a `SUM(price)` query where the subscription dates overlap with the requested period.*


5. **HTTP Handlers:**
* Implement handlers using `net/http` or a router like `chi` or `gin`.
* Bind JSON request bodies to structs.


6. **Refinement:**
* Add Logging middleware.
* Add Swagger annotations.
* Create `docker-compose.yml`.


7. **Final Review:**
* Test all endpoints via Swagger UI.
* Verify "Total Cost" logic manually.
* Ensure no sensitive data (passwords) is hardcoded (use env vars).



Would you like me to generate the **SQL query for the total cost calculation** or the **Dockerfile** structure for you?