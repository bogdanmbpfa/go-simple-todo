package main

import (
	"log"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"go-simple-todo/server/todo"
)

func main() {
	store := todo.NewStore()
	router := gin.Default()
	router.Use(cors.New(cors.Config{
		AllowOrigins: []string{"http://localhost:3000"},
		AllowMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders: []string{"Origin", "Content-Type", "Accept"},
	}))

	todo.Register(router.Group("/api"), store)

	if err := router.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
