package middleware

import (
    "context"
    "net/http"
    "strings"

    "filevault/internal/util" 
)

func JWTMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        // Get token from Authorization header
        authHeader := r.Header.Get("Authorization")
        if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
            http.Error(w, "Missing or invalid token", http.StatusUnauthorized)
            return
        }
        // removed Bearer text
        tokenStr := strings.TrimPrefix(authHeader, "Bearer ")

        // Validate and parse token
        claims, err := util.ValidateToken(tokenStr)
        if err != nil {
            http.Error(w, "Invalid token", http.StatusUnauthorized)
            return
        }

        // Extract user ID from claims and inject into context
        userID := uint(claims["user_id"].(float64)) // GORM uses uint
        ctx := context.WithValue(r.Context(), "userID", userID)

        // Pass request to next handler
        next.ServeHTTP(w, r.WithContext(ctx))
    })
}
