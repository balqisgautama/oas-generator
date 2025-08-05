// main.go

// @title Echo Swagger Example API
// @version 1.0
// @description This is a sample server using Echo and Swaggo
// @host localhost:8080
// @BasePath /api/v1

package main

import (
	"net/http"

	_ "oas-generator/docs" // import your generated docs

	"github.com/labstack/echo/v4"
	echoSwagger "github.com/swaggo/echo-swagger"
)

// User example response struct
type User struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// GetUser godoc
// @Summary Get a user by ID
// @Description Returns a user
// @Tags users
// @Accept  json
// @Produce  json
// @Param id path int true "User ID"
// @Success 200 {object} User
// @Router /api/v1/users/{id} [get]
func GetUser(c echo.Context) error {
	id := c.Param("id")
	return c.JSON(http.StatusOK, User{ID: 1, Name: "User " + id})
}

func main() {
	e := echo.New()

	// Swagger route
	e.GET("/swagger/*", echoSwagger.WrapHandler)

	// API route
	e.GET("/api/v1/users/:id", GetUser)

	e.Logger.Fatal(e.Start(":8080"))
}
