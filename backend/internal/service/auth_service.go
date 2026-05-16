package service

import (
	"errors"
	"filevault/internal/dto"
	"filevault/internal/repo"
	"filevault/internal/util"
	"golang.org/x/crypto/bcrypt"
	"log"
	"strings"
)

func Register(req dto.RegisterRequest) error {
	// Step 1: Hash the password securely
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return errors.New("failed to hash password")
	}

	// Step 2: Save the user to the database
	err = repo.CreateUser(req.Email, string(hash))
	if err != nil {
		// Check for duplicate email error
		if strings.Contains(err.Error(), "duplicate key value") {
			return errors.New("email already registered")
		}
		return err
	}

	return nil
}

// Login authenticates the user and returns a JWT token
func Login(req dto.LoginRequest) (dto.AuthResponse, error) {
	log.Println("Email received:", req.Email)
	log.Println("Password received:", req.Password)
	// Step 1: Find user by email
	user, err := repo.GetUserByEmail(req.Email)
	if err != nil {
		return dto.AuthResponse{}, errors.New("invalid credentials")
	}

	// Step 2: Compare hashed password with input
	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password))
	if err != nil {
		return dto.AuthResponse{}, errors.New("invalid credentials")
	}

	// Step 3: Generate JWT token
	token, err := util.GenerateJWT(user.ID)
	if err != nil {
		return dto.AuthResponse{}, err
	}

	// Step 4: Return token in response
	return dto.AuthResponse{Token: token}, nil
}
