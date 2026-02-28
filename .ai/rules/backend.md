---

# Backend Engineering Rules

*Go + GraphQL + gqlgen + SQLite + sqlc*

---

## 1. Core Stack

Backend stack:

* Go
* GraphQL
* gqlgen
* SQLite
* sqlc
* Clean Architecture (modular domain structure)

---

## 2. Architectural Principles

### 2.1 Schema-First (GraphQL)

* GraphQL schema is the API contract and source of truth.
* Schema must be defined before running gqlgen generation.
* Use `autobind` to bind GraphQL types to domain models.
* Do not place business logic in GraphQL layer.

---

### 2.2 SQL-First (Database)

* Database schema is defined using SQL migrations.
* All queries must be written manually in `.sql` files.
* sqlc generates type-safe Go code from SQL.
* No ORM allowed.
* No dynamic query builders.

---

### 2.3 Strict Layer Separation

Flow must always be:

```text
Resolver → Service → Repository (sqlc) → Database
```

Forbidden in resolvers:

* Database access
* Business rules
* Direct sqlc usage
* Cross-domain orchestration

Resolvers are transport adapters only.

---

## 3. Folder Structure

```text
internal/
  user/
    service.go
    repository.go

models/
  user.go

db/
  migrations/
  queries/
    user.sql
  sqlc.yaml

graph/
  schemas/
    user.graphql
  resolver/
  generated/
```

---

## 4. Database Rules (SQLite + sqlc)

### 4.1 Migrations

* All schema changes must go through SQL migration files.
* No schema creation inside application runtime.
* Use proper constraints:

  * PRIMARY KEY
  * UNIQUE
  * NOT NULL
  * FOREIGN KEY

Example:

```sql
CREATE TABLE users (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    email TEXT NOT NULL UNIQUE,
    role TEXT NOT NULL
);
```

---

### 4.2 Queries (MANDATORY)

All queries must be written inside:

```text
db/queries/{entity}.sql
```

Example:

```sql
-- name: CreateUser :one
INSERT INTO users (id, name, email, role)
VALUES (?, ?, ?, ?)
RETURNING *;

-- name: GetUserByID :one
SELECT * FROM users WHERE id = ?;

-- name: ListUsers :many
SELECT * FROM users;
```

Rules:

* Always name queries clearly.
* Use `:one`, `:many`, `:exec` correctly.
* Do not write SQL inside Go files.
* Never use raw `database/sql` in service or resolver.

---

### 4.3 sqlc Usage

* Generated code from sqlc is read-only.
* Repository layer wraps sqlc-generated methods.
* Do not expose sqlc types outside repository.
* Convert sqlc models to domain models in repository.

---

## 5. Domain Model Rules (models/)

### 5.1 Models Must Be Created First

All domain models must be manually created in:

```text
models/{name}.go
```

Example:

```go
package models

type User struct {
    ID    string `json:"id" validate:"required"`
    Name  string `json:"name" validate:"required,min=3,max=100"`
    Email string `json:"email" validate:"required,email"`
    Role  UserRole `json:"role" validate:"required"`
}
```

---

### 5.2 Validation Tags Required

Each field must include:

* `json`
* `validate`

Optional fields must use `omitempty`.

Validation happens in service layer.

---

## 6. Enum & Constants Rules

Enums must be defined as typed strings with constants.

Example:

```go
type UserRole string

const (
    UserRoleAdmin UserRole = "ADMIN"
    UserRoleUser  UserRole = "USER"
)
```

Rules:

* Use ALL CAPS values.
* Never use raw strings in service.
* Store enum values as TEXT in SQLite.

---

## 7. GraphQL Schema Rules

Schema files must be created in:

```text
graph/schemas/{name}.graphql
```

Example:

```graphql
type User {
  id: ID!
  name: String!
  email: String!
  role: UserRole!
}

enum UserRole {
  ADMIN
  USER
}

input CreateUserInput {
  name: String!
  email: String!
  role: UserRole!
}
```

---

### 7.1 Schema Guidelines

* Use `ID!` for primary key.
* Use `!` for required fields.
* Separate input types.
* Do not expose internal DB-only fields.
* Keep schema clean and explicit.

---

## 8. Code Generation Rules

After:

1. Migration created
2. SQL queries written
3. Run sqlc generate
4. Domain model created
5. GraphQL schema created

Run:

```bash
make generate.sqlc
make generate.gql
```

Strict rules:

* Never edit generated files.
* Never modify code in `graph/generated`.
* Never modify code in sqlc generated folder.

---

## 9. Repository Rules

Repository layer:

* Wraps sqlc generated queries.
* Converts sqlc structs → domain models.
* No business logic.
* No GraphQL types.
* Handles DB errors mapping.

Repository must depend on sqlc, not the other way around.

---

## 10. Service Layer Rules

Service layer:

* Contains business logic.
* Runs validation.
* Orchestrates repository calls.
* Handles transactions if needed.
* Converts errors to application-level errors.

All business rules must live here.

---

## 11. Resolver Rules

Resolver must:

* Call service
* Map GraphQL input → domain model
* Return response

Resolver must NOT:

* Use sqlc directly
* Write SQL
* Contain business logic
* Contain transactions

Resolvers must stay thin.

---

## 12. Error Handling

* Do not expose raw SQL errors.
* Map constraint errors (e.g. UNIQUE) to domain errors.
* Keep error messages consistent.
* Avoid leaking internal database details.

---

## 13. Clean Code Rules

* No magic strings.
* No raw SQL outside `db/queries`.
* No ORM.
* No circular dependencies.
* Generated code is read-only.
* Keep domain independent from GraphQL and sqlc.

---

## 14. AI Enforcement Rules

When AI generates backend code, it MUST:

* Create SQL migration if needed.
* Create SQL query file.
* Use sqlc patterns.
* Create domain model.
* Create GraphQL schema.
* Respect layer separation.
* Never edit generated files.
* Keep resolver thin.
* Put business logic in service only.

---

This document is mandatory for all backend implementation and refactoring.
