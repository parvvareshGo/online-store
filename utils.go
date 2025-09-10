package main

import (
	"time"

	"golang.org/x/crypto/bcrypt"
)
// HashPassword returns bcrypt hash of the password.
func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}


// CheckPasswordHash compares password with bcrypt hash.
func CheckPasswordHash(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

// NowUTC returns current UTC time (helper).
func NowUTC() time.Time {
	return time.Now().UTC()
}

