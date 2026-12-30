package main

import (
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	db "github.com/BOLD-OF-KING/Gin-Handson/DB"
	"github.com/BOLD-OF-KING/Gin-Handson/events"
	"github.com/BOLD-OF-KING/Gin-Handson/middlewares"
	"github.com/BOLD-OF-KING/Gin-Handson/utils"
)

func main() {

	db.InitDB()

	server := gin.Default()

	server.GET("/events", getEvents)
	server.GET("/events/:id", getEvent)
	server.PUT("/events/:id", updateEvent)

	group := server.Group("/")
	// Use method used to add middle here , we add function to run first
	group.Use(middlewares.Authentication)
	// Added POST to the group
	group.POST("/events", createEvents)

	server.POST("/signup", createUser)
	server.POST("/login", login)
	server.Run(":8080")

}

func login(context *gin.Context) {
	var user events.User

	err := context.ShouldBindJSON(&user)

	if err != nil {

		context.JSON(http.StatusBadRequest, gin.H{"message": "Not able to parse the request"})
		return
	}

	err = user.ValidateCredentials()

	fmt.Println("Error", err)

	if errors.Is(err, events.ErrInvalidCredentials) {
		context.JSON(http.StatusUnauthorized, gin.H{"message": "Email or password is wrong"})
		return
	}
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": err})
		return
	}

	token, err := utils.CreateJWT(user.Email, user.ID)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	context.JSON(http.StatusOK, gin.H{"message": "login successful", "token": token})
}

func createUser(context *gin.Context) {
	var user events.User

	err := context.ShouldBindJSON(&user)

	if err != nil {

		context.JSON(http.StatusBadRequest, gin.H{"message": "Not able to parse the request"})
		return
	}

	if err := user.Save(); err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"error": "could not save event"})
	}

	context.JSON(http.StatusOK, gin.H{"message": "New user created"})
}

func updateEvent(context *gin.Context) {

	id, err := strconv.ParseInt(context.Param("id"), 10, 64)

	if err != nil {

		context.JSON(http.StatusBadRequest, gin.H{"message": "Not able to parse the request"})
		return
	}
	_, err = events.GetEventByID(id)

	if errors.Is(err, sql.ErrNoRows) {
		context.JSON(http.StatusNotFound, gin.H{"message": "event not found"})
		return
	}
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "could not fetch event"})
		return
	}

	var event events.Event

	err = context.ShouldBindJSON(&event)

	if err != nil {

		context.JSON(http.StatusBadRequest, gin.H{"message": "Not able to parse the request"})
		return
	}

	event.ID = id
	if err := event.Update(); err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "could not update event"})
		return
	}

	context.JSON(http.StatusOK, gin.H{"message": "event updated", "events": event})

}

func getEvent(context *gin.Context) {

	idStr := context.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)

	if err != nil {

		context.JSON(http.StatusBadRequest, gin.H{"message": "Not able to parse the request"})
		return
	}
	event, err := events.GetEventByID(id)

	if errors.Is(err, sql.ErrNoRows) {
		context.JSON(http.StatusNotFound, gin.H{"message": "event not found"})
		return
	}
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "could not fetch event"})
		return
	}

	context.JSON(http.StatusOK, event)

}

func getEvents(context *gin.Context) {
	events, err := events.GetAllEvents()
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "Not able to fetch the data"})
		return
	}
	context.JSON(http.StatusOK, events)
}

func createEvents(context *gin.Context) {

	token := context.Request.Header.Get("Authorization")

	fmt.Println(token)

	var event events.Event

	err := context.ShouldBindJSON(&event)

	if err != nil {

		context.JSON(http.StatusBadRequest, gin.H{"message": "Not able to parse the request"})
		return
	}

	event.UserID = 1

	if err := event.Save(); err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"error": "could not save event"})
	}

	context.JSON(http.StatusOK, event)

}
