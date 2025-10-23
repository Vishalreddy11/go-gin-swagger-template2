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
- **Postgres Support**: if environment variables db_host, db_user, db_pass, and db_name are set and a connection is successful, data will be stored in postgres

---

## 🛠️ Prerequisites
- Go 1.23+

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

# 🧱 Offline Dependency Management (Vendoring Policy)

This project is designed to build successfully **inside restricted environments** (e.g., internal OpenShift pipelines without external internet or public Go proxy access).  
To ensure fully offline builds, **all Go dependencies must be vendored locally** before committing.

## Why vendoring is required
- Corporate networks block public module proxies like `proxy.golang.org`.
- Pipelines cannot reach `github.com` or `go.dev` during image builds.
- Vendoring allows all dependencies to be packaged within the repo, so Docker builds work entirely offline.

## Required steps (before pushing or running the pipeline)
Run these commands **locally** (on your laptop or workstation with internet):

```bash
# 1. Clean up and sync module dependencies
go mod tidy

# 2. Vendor all dependencies into ./vendor
go mod vendor

# 3. (Optional) Regenerate Swagger docs if needed
swag init -g cmd/server/main.go -o api/docs
```

This will:
- Update `go.mod` and `go.sum` properly  
- Create a `vendor/` folder containing all required packages  
- Ensure Docker and pipeline builds use `-mod=vendor` (already configured in the Dockerfile)

## Build verification
You should be able to build locally **without internet** using:
```bash
go build -mod=vendor ./cmd/server
```

If that succeeds, your pipeline build will also succeed.

## 🔒 Important notes
- **Do not delete** the `vendor/` directory.
- **Do not rely on** `go mod download` or `go get` inside containers or pipelines.
- **Do not modify** the `Dockerfile` to pull dependencies online — it is intentionally set to `-mod=vendor`.
- Always commit the full `vendor/` folder and `api/docs/` Swagger files.

---

### ⚙️ Common Build Failures & Fixes

| Error | Cause | Fix |
|-------|--------|-----|
| `lookup proxy.golang.org: no such host` | Pipeline tried to reach public Go proxy | Run `go mod vendor` locally and commit `vendor/` |
| `error obtaining VCS status: signal: segmentation fault` | Go 1.18+ VCS stamping without `.git` folder | Add `-buildvcs=false` to `go build` (already in Dockerfile) |
| `module not found` | Missing vendor or outdated modules | Run `go mod tidy && go mod vendor` again |
