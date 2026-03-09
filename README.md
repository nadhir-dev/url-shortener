# url-shortener

# URL Shortener API

A fast and minimal URL Shortener built with **Go**, **Fiber**, and **PostgreSQL**.
This service allows users to create short links, manage them, and redirect visitors to the original URLs.

---

## Features

- User authentication (signup / signin)
- Create short links
- Update or delete links
- Pause or resume links
- Redirect using signature or link ID
- Plan upgrade / downgrade
- Middleware-based authentication
- SQLC for type-safe database queries

---

## Tech Stack

- Go
- Fiber
- PostgreSQL
- SQLC
- Docker

---

## Project Structure

```
url-shortener
│url-shortener
│
├── db
│   └── sqlc                # SQLC generated queries and database models
│
├── internal
│
│   ├── api                 # Route definitions
│
│   ├── delivery
│   │   └── http            # HTTP handlers (Fiber controllers)
│   │       ├── link_handler.go
│   │       ├── redirect_handler.go
│   │       ├── user_handler.go
│   │       └── user_dto.go
│
│   ├── domain              # Core business entities
│   │       ├── link.go
│   │       ├── redirect.go
│   │       └── user.go
│
│   ├── infrastructure
│   │   └── database        # Repository implementations
│   │       ├── link_repository.go
│   │       └── user_repository.go
│   │       └── redirect_repository.go
│
│   ├── middlewares         # Authentication and request middlewares
│
│   ├── usecase             # Business logic layer
│   │       ├── link_usecase.go
│   │       ├── redirect_usecase.go
│   │       └── user_usecase.go
│
│   └── utils               # Helper utilities
│
├── .env                    # Environment variables
├── dockerfile              # Docker build configuration
├── go.mod                  # Go dependencies
└── .gitignore
```

---

## Environment Variables

Create a `.env` file.

Example:

```
DB_URL=somedburl
PORT=8080
JWT_SECRET=your_secret
```

---

## Running the Project

### 1. Clone repository

```
git clone https://github.com/nadhir-dev/url-shortener.git
cd url-shortener
```

### 2. Run database

Make sure PostgreSQL is running.

Example connection:

```
postgres://dev_user:password@localhost:5432/dev_db
```

### 3. Run migrations

```
migrate -path db/migrations -database "postgres://dev_user:password@localhost:5432/dev_db?sslmode=disable" up
```

### 4. Start the server

```
go run cmd/main.go
```

Server runs on:

```
http://localhost:8080
```

---

## Docker

Build image:

```
docker build -t url-shortener .
```

Run container:

```
docker run -p 8080:8080 --env-file .env url-shortener
```

---

## API Endpoints

### Users

| Method | Endpoint           | Description    |
| ------ | ------------------ | -------------- |
| POST   | `/users/signup`    | Create account |
| POST   | `/users/signin`    | Login          |
| PATCH  | `/users/me`        | Update profile |
| DELETE | `/users/me`        | Delete account |
| POST   | `/users/upgrade`   | Upgrade plan   |
| DELETE | `/users/downgrade` | Downgrade plan |

---

### Links

| Method | Endpoint            | Description       |
| ------ | ------------------- | ----------------- |
| POST   | `/links/`           | Create short link |
| GET    | `/links/`           | Get user's links  |
| GET    | `/links/:id`        | Get link details  |
| PATCH  | `/links/:id`        | Update link       |
| DELETE | `/links/:id`        | Delete link       |
| PATCH  | `/links/:id/pause`  | Pause link        |
| PATCH  | `/links/:id/resume` | Resume link       |

---

### Redirect

| Method | Endpoint         | Description                    |
| ------ | ---------------- | ------------------------------ |
| ALL    | `/to/:signature` | Redirect using short signature |
| ALL    | `/redirect/:id`  | Redirect using link ID         |

Example:

```
http://localhost:8080/to/abc123
```

---

## Authentication

Protected routes require a **JWT token**.

Example header:

```
Authorization: Bearer <token>
```

---

## Example Response

Short link creation:

```
{
  "id": 12,
  "original_url": "https://example.com",
  "signature": "abc123"
}
```

---

## Future Improvements

- Analytics for clicks
- Rate limiting
- Custom domains
- Link expiration
- Admin dashboard

---

## Author

Nadhir
Software Engineer
