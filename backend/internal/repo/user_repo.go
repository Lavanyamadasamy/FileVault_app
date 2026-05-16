package repo

import (
    "filevault/internal/db"
    "filevault/internal/model"
    "gorm.io/gorm"
)

// CreateUser inserts a new user into the database using GORM
func CreateUser(email, passwordHash string) error {
    user := model.User{
        Email:        email,
        PasswordHash: passwordHash,
    }

    // Save the user to the database
    result := db.DB.Create(&user)

    // Return any error that occurred during creation
    return result.Error
}

// GetUserByEmail retrieves a user by email using GORM
func GetUserByEmail(email string) (model.User, error) {
    var user model.User

    // Query the database for a user with the given email
    result := db.DB.Where("email = ?", email).First(&user)

    // If no record is found, return a specific error
    if result.Error != nil {
        if result.Error == gorm.ErrRecordNotFound {
            return model.User{}, result.Error
        }
        return model.User{}, result.Error
    }

    return user, nil
}
