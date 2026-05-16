package main

import (
    "log"
    "net/http"
    "os"

    "filevault/internal/db"
    "filevault/internal/router"
    "filevault/internal/storage"

    "github.com/gorilla/mux"
    "github.com/joho/godotenv"
)

func main() {
    // Load environment variables from .env file
    err := godotenv.Load()
    if err != nil {
        log.Fatal("Error loading .env file")
    }

    // Step 1: Initialize the database connection
    db.InitDB()

    // Step 2: Initialize MinIO client
    storage.InitMinIO()

    // Step 3: Set up Gorilla Mux router
    r := mux.NewRouter()
    //Used for routing
    router.AuthRoutes(r)

    // Step 4: Start the server
    port := os.Getenv("PORT")
    if port == "" {
        port = "8080" // fallback default
    }

    log.Println("Backend running on :" + port)
    http.ListenAndServe(":"+port, r)
}
