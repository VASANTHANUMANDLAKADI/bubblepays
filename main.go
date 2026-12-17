package main

import (
	"context"
	"log"
	"net/http"

	"github.com/vasanth/bubblepays/db"
	"github.com/vasanth/bubblepays/internal/handler"
	"github.com/vasanth/bubblepays/internal/repository"
)

func main() {

	ctx := context.Background()

	// Database connection
	pool, err := db.ConnectDB(ctx)
	if err != nil {
		log.Fatal("Database connection failed:", err)
	}
	defer pool.Close()

	// Initialize repositories
	userRepo := repository.NewUserRepository(pool)
	addressRepo := repository.NewAddressRepository(pool)

	// Initialize handlers
	userHandler := handler.NewUserHandler(userRepo)
	addressHandler := handler.NewAddressHandler(addressRepo)

	// User API routes
	http.HandleFunc("/create/user", userHandler.CreateUser)
	http.HandleFunc("/get/users", userHandler.GetUsers)
	http.HandleFunc("/get/user", userHandler.GetUserByID)
	http.HandleFunc("/update/user", userHandler.UpdateUser)
	http.HandleFunc("/delete/user", userHandler.DeleteUser)

	// Address API routes
	http.HandleFunc("/create/address", addressHandler.CreateAddress)
	http.HandleFunc("/get/addresses", addressHandler.GetAddresses)
	http.HandleFunc("/get/address", addressHandler.GetAddressByID)
	http.HandleFunc("/update/address", addressHandler.UpdateAddress)
	http.HandleFunc("/delete/address", addressHandler.DeleteAddress)

	// Start HTTP server
	port := ":8080"

	log.Println("BubblePays API started successfully on port", port)

	err = http.ListenAndServe(port, nil)
	if err != nil {
		log.Fatal(err)
	}
}
