# music-album-api-mvc

## Overview

This project is an API application built with the MVC architecture to manage music albums. It allows users to create, update, delete, and read for albums.

## Features

- Create, read, update, and delete albums (CRUD)

## Tech Stack

- Language: Go (>= 1.24)
- Web framework: Gin
- Database: MySQL, SQLite
- ORM/DB tooling: GORM
- Containerization: Docker, Docker Compose
- Build / task runner: make

## Project Structure

```
.
├── api                         # OpenAPI spec and generated code
│   ├── api.gen.go
│   ├── config.yaml
│   └── openapi.yaml
├── app
│   ├── controllers
│   │   ├── album_test.go
│   │   ├── album.go
│   │   ├── health_test.go
│   │   └── health.go
│   └── models
│       ├── album_test.go
│       ├── album.go
│       ├── category_test.go
│       ├── category.go
│       └── db.go
├── compose.yml                 # API and DB containers
├── configs
│   ├── config_test.go
│   └── config.go
├── Dockerfile                  # API server's image definition
├── external-apps
│   └── db
│       └── init.sql            # For migration
├── go.mod
├── go.sum
├── integration
│   └── health
│       └── health_test.go
├── main.go
├── Makefile
├── pkg
│   ├── logger
│   │   └── logger.go
│   ├── networks.go
│   ├── tester
│   │   ├── mock.go
│   │   └── sqlite_suite.go
│   └── times.go
└── README.md
```

## Getting Started

Prerequisites:

- Docker & Docker Compose
- make
- Go

1. Clone the repository:

  ```bash
  git clone https://github.com/Rtosshy/music-album-api-mvc.git
  ```

2. Build DB image:

  ```bash
  make docker-build
  ```

3. Run database container:

  ```bash
  make external-up
  ```

4. Run API server:

  ```bash
  make run
  ```

## API Usage

- `POST /albums` - create a new album
- `GET /albums/:id` - get an album
- `PATCH /albums/:id` - update an album
- `DELETE /albums/:id` - delete an album
