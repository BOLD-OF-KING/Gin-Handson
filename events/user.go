package events

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	db "github.com/BOLD-OF-KING/Gin-Handson/DB"
	"github.com/BOLD-OF-KING/Gin-Handson/utils"
	"golang.org/x/crypto/bcrypt"
)

type User struct {
	ID       int64
	Email    string `binding:"required"`
	Password string `binding:"required"`
}

func (u *User) Save() error {

	hash, err := utils.GenerateHash(u.Password)

	fmt.Println(hash)
	if err != nil {
		return fmt.Errorf("insert user: %w", err)
	}

	result, err := db.DB.Exec(
		`INSERT INTO users (email, password) VALUES (?, ?)`,
		u.Email, hash)

	if err != nil {
		return fmt.Errorf("insert user: %w", err)
	}

	u.ID, err = result.LastInsertId()
	if err != nil {
		return fmt.Errorf("get user id: %w", err)
	}
	return nil

}

var ErrInvalidCredentials = errors.New("invalid credentials")

func (u *User) ValidateCredentials() error {
	var hash string
	start := time.Now()
	err := db.DB.QueryRow(
		`SELECT id, password FROM users WHERE email = ?`, u.Email,
	).Scan(&u.ID, &hash)

	fmt.Printf("slect took %s", time.Since(start))
	if errors.Is(err, sql.ErrNoRows) {
		return ErrInvalidCredentials
	}
	if err != nil {
		return fmt.Errorf("get user: %w", err)
	}

	start = time.Now()
	err = bcrypt.CompareHashAndPassword([]byte(hash), []byte(u.Password))
	fmt.Printf("bcrypt took %s", time.Since(start))
	if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
		return ErrInvalidCredentials
	}

	if err != nil {
		return fmt.Errorf("compare password: %w", err)
	}
	return nil
}
