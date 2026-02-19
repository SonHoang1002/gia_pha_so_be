package main

import (
	"ALL_IN_PROJECT/handlers/auth"
	handlers "ALL_IN_PROJECT/handlers/user"
	"fmt"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	ginRouter := gin.Default()
	ginRouter.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "Hello World",
		})
	})

	ginRouter.POST("/auth/register", auth.Register)
	ginRouter.POST("/auth/login", auth.Login)

	ginRouter.POST("/user/update/", handlers.UpdateMemberByUId)

	fmt.Println("Server running on port 8080")
	err := ginRouter.Run(":8080")
	if err != nil {
		log.Fatal(err)
		return
	}

}

//http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
//	fmt.Fprintf(w, "Hello World")
//})
//http.HandleFunc("/hi", func(w http.ResponseWriter, r *http.Request) {
//	fmt.Fprintf(w, "Hi")
//})
//port := ":5000"
//fmt.Print("Listening on port: http://localhost", port)
//http.ListenAndServe(port, nil)
