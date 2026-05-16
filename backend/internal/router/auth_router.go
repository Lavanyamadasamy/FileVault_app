package router

import (
	"filevault/internal/controller"
	"filevault/internal/middleware"
	"github.com/gorilla/mux"
	"net/http"
)

// withCORS wraps a handler to add CORS headers and handle OPTIONS requests
//this function is a CORS middleware that wraps any HTTP handler and ensures your backend can be safely accessed from 
//browsers running on different origins (like your frontend on localhost:3000 calling an API on localhost:8080).
func withCORS(handler http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Access-Control-Allow-Origin", "*")//Allows requests from any origin (*)
        w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
        w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
        w.Header().Set("Access-Control-Allow-Credentials", "true")

        if r.Method == http.MethodOptions {
            w.WriteHeader(http.StatusOK)
            return
        }

        handler.ServeHTTP(w, r)
    })
}


// AuthRoutes registers authentication-related routes
func AuthRoutes(router *mux.Router) {
	router.Handle("/api/register", withCORS(http.HandlerFunc(controller.RegisterHandler))).Methods("OPTIONS", "POST")
	router.Handle("/api/login", withCORS(http.HandlerFunc(controller.LoginHandler))).Methods("OPTIONS", "POST")
	router.Handle("/api/events", withCORS(http.HandlerFunc(controller.EventStreamHandler))).Methods("OPTIONS", "GET")
	router.Handle("/api/search", withCORS(middleware.JWTMiddleware(http.HandlerFunc(controller.SearchHandler)))).Methods("OPTIONS", "GET")
    router.Handle("/api/files/preview/{filename}", withCORS(http.HandlerFunc(controller.FilePreviewHandler))).Methods("OPTIONS", "GET")
    router.Handle("/api/files", withCORS(middleware.JWTMiddleware(http.HandlerFunc(controller.GetFilesHandler)))).Methods("OPTIONS", "GET")
    router.Handle("/api/files/{filename}/download", withCORS(middleware.JWTMiddleware(http.HandlerFunc(controller.DownloadFileHandler)))).Methods("OPTIONS", "GET")
    router.Handle("/api/upload-chunk", withCORS(middleware.JWTMiddleware(http.HandlerFunc(controller.UploadChunkHandler)))).Methods("OPTIONS", "POST")
    router.Handle("/api/stitch-file", withCORS(middleware.JWTMiddleware(http.HandlerFunc(controller.StitchFileHandler)))).Methods("OPTIONS", "POST")
}
