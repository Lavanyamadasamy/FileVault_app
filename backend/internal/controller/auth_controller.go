package controller

import (
	"encoding/json"
	"filevault/internal/dto"
	"filevault/internal/service"
	"net/http"
    "strings"
)

// RegisterHandler handles user registration requests
func RegisterHandler(w http.ResponseWriter, r *http.Request) {
	// Decode JSON body into RegisterRequest struct
	var req dto.RegisterRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "Invalid request format", http.StatusBadRequest)
		return
	}
      // Check for missing fields
      missing := []string{}
      if req.Email == "" {
          missing = append(missing, "email")
      }
      if req.Password == "" {
          missing = append(missing, "password")
      }
      if len(missing) > 0 {
          http.Error(w, "Missing field(s): "+strings.Join(missing, ", "), http.StatusBadRequest)
          return
      }
    
	// Call service layer to register user
	err = service.Register(req)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{
			"message": err.Error(),
		})
		return
	}

	// Respond with success
	w.WriteHeader(http.StatusCreated)
	w.Write([]byte("User registered successfully"))
}

// LoginHandler handles user login requests
func LoginHandler(w http.ResponseWriter, r *http.Request) {
	/* This line creates an empty struct of type LoginRequest like
		 req = LoginRequest{
	    //Email: "",     // empty string
	    //Password: "",  // empty string
	}*/
	var req dto.LoginRequest
	//This line reads the body of the HTTP request (which is JSON) and fills the req struct with matching fields.
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "Invalid request format", http.StatusBadRequest)
		return
	}

	// Call service layer to authenticate user
	res, err := service.Login(req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}

	// Respond with JWT token
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(res)
}
