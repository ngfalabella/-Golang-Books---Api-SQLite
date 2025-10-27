# 📚 Golang Books API — SQLite

### 🇪🇸 Español

Este proyecto es uno de mis primeros desarrollos en **Go (Golang)**.  
Su objetivo fue aprender la estructura básica de un backend con **Go**, aplicando conceptos como:

- Organización por capas: `store` (datos), `service` (lógica de negocio) y `transport` (HTTP handlers).
- Uso de **SQLite** como base de datos ligera integrada.
- Implementación de un CRUD completo para manejar libros.

#### 🚀 Características
- `GET /books` → Obtiene todos los libros  
- `GET /books/{id}` → Obtiene un libro por ID  
- `POST /books` → Crea un nuevo libro  
- `PUT /books/{id}` → Actualiza un libro existente  
- `DELETE /books/{id}` → Elimina un libro

#### 🏗️ Estructura del proyecto
```
.
├── main.go                # Punto de entrada. Inicia servidor y dependencias
├── internal/
│   ├── store/             # Acceso a datos (SQL queries)
│   ├── service/           # Lógica de negocio
│   └── transport/         # Rutas HTTP y Handlers
└── books.db               # Base de datos SQLite
```

#### 🧩 Tecnologías
- Go (net/http, database/sql)
- SQLite (driver: `github.com/mattn/go-sqlite3`)
- Patrón de capas (Clean Architecture básica)

---

### 🇬🇧 English

This project is one of my first Go (Golang) applications.  
Its goal was to learn the basics of Go backend structure by building a small **Books API** with **SQLite**.

#### 🚀 Features
- `GET /books` → Get all books  
- `GET /books/{id}` → Get a book by ID  
- `POST /books` → Create a new book  
- `PUT /books/{id}` → Update a book  
- `DELETE /books/{id}` → Delete a book

#### 🏗️ Project structure
```
.
├── main.go                # Entry point. Starts server and dependencies
├── internal/
│   ├── store/             # Data access (SQL queries)
│   ├── service/           # Business logic
│   └── transport/         # HTTP routes and handlers
└── books.db               # SQLite database
```

#### 🧩 Stack
- Go (net/http, database/sql)
- SQLite (`github.com/mattn/go-sqlite3`)
- Basic layered (Clean Architecture) design

---

> 🧠 *This project helped me understand how Go organizes code, manages dependencies, and connects HTTP, services, and data layers in a clean and simple way.*
