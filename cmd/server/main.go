package main

import (
	"fmt"
	"go-gin-swagger-template/internal/db"
	"go-gin-swagger-template/internal/routes"
	"os"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	docs "go-gin-swagger-template/api/docs"
)

func main() {
	host := os.Getenv("db_host")

	if host == "" {
		fmt.Println("⚠️  no 'db_host' provided — using in-memory storage (ephemeral, not persistent).")
	} else if err := db.InitDB(); err != nil {
		fmt.Printf("❌ failed to connect to Postgres (%s): %v\n", host, err)
		fmt.Println("⚠️  falling back to in-memory storage (ephemeral, not persistent).")
	} else {
		fmt.Printf("✅ connected to Postgres at host %s\n", host)
	}

	r := gin.Default()
	docs.SwaggerInfo.BasePath = "/"
	docs.SwaggerInfo.Host = "localhost:8080"

	routes.Register(r)
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	fmt.Println("➡️  Swagger docs: http://localhost:8080/swagger/index.html")
	r.Run(":8080")
}
