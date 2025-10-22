# 🐹 User Profile Service (Go + Gin + Swagger)

This is a **starter template** for building REST APIs in Go using the **Gin framework** and **Swagger (OpenAPI)**.  
It demonstrates an enterprise-style **User Profile Service** that you can fork and extend.

---

## 🚀 Features
- REST API with **Gin**
- **Swagger UI** for live documentation
- **In-memory storage** (no database, easy to start)
- Clean folder structure for **enterprise-grade projects**
- Ready-to-use **Dockerfile**

---

## 📂 Project Structure
```
go-gin-swagger-template/
├── api/docs/             # Swagger docs (generated, gitignored)
├── cmd/server/main.go    # Entrypoint
├── internal/
│   ├── handlers/         # HTTP handlers
│   ├── models/           # Data models
│   └── routes/           # Route registration
├── Dockerfile
├── go.mod
├── go.sum
└── README.md
```

---

## 🛠️ Prerequisites
- Go 1.23+
- Docker (For container builds)

Install Swagger tool:
```bash
go install github.com/swaggo/swag/cmd/swag@latest
```

### Setup PATH for `swag`

#### Mac / Linux (zsh/bash)
```bash
echo 'export PATH=$PATH:$(go env GOPATH)/bin' >> ~/.zshrc
source ~/.zshrc
```

#### Windows (PowerShell)
```powershell
setx PATH "$($env:PATH);$(go env GOPATH)\bin"
```

Restart your terminal after running this command.

---

## ▶️ Running Locally
Clone this repo:
```bash
git clone https://github.com/your-org/go-gin-swagger-template.git
cd go-gin-swagger-template
```

Install dependencies:
```bash
go mod tidy
```

Generate Swagger docs:
```bash
swag init -g cmd/server/main.go -o api/docs
```

Run the server:
```bash
go run cmd/server/main.go
```

---

## 🌐 Endpoints

Once running locally:

- Swagger UI → [http://localhost:8080/swagger/index.html](http://localhost:8080/swagger/index.html)  
- Health check → [http://localhost:8080/healthz](http://localhost:8080/healthz)  
- Root landing → [http://localhost:8080/](http://localhost:8080/)  

> ⚠️ **Note:** `localhost:8080` is for local development only.  
> When deployed to a cluster, your service endpoints will change (e.g., behind an ingress or gateway).

---

## 📌 Example Usage

### Create a user
```bash
curl -X POST http://localhost:8080/users \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Alice",
    "email": "alice@example.com",
    "role": "admin"
  }'
```

**Response:**
```json
{
  "id": "c8d6b774-9b17-4d1f-b6ff-b5a36c9b7c35",
  "name": "Alice",
  "email": "alice@example.com",
  "role": "admin"
}
```

### Get user by ID
```bash
curl http://localhost:8080/users/<id>
```

### List all users
```bash
curl http://localhost:8080/users
```

---

## 🛠 Troubleshooting

- **`swag: command not found`**  
  - On Mac/Linux: make sure `$(go env GOPATH)/bin` is in your PATH.  
  - On Windows: ensure `$(go env GOPATH)\bin` is added to PATH (use PowerShell command above).  

- **Swagger docs missing?**  
  Run `swag init -g cmd/server/main.go -o api/docs` to regenerate.

---

## 📚 Resources
- [Gin Documentation](https://gin-gonic.com/docs/)
- [Swagger (OpenAPI)](https://swagger.io/specification/)
- [Swaggo GitHub](https://github.com/swaggo/swag)
