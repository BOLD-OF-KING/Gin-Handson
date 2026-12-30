package utils

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const masterKey = "aaaaaaaaaaaaaaaaa"

func CreateJWT(email string, id int64) (string, error) {

	// secret := os.Getenv("JWT_SECRET")

	// if secret == "" {
	// 	return "", errors.New("JWT_SECRET is not set")
	// }

	token := jwt.NewWithClaims(jwt.SigningMethodHS512, jwt.MapClaims{
		"email":   email,
		"user_id": id,
		"exp":     time.Now().Add(time.Second * 60).Unix(),
	})

	return token.SignedString([]byte(masterKey))
}

func ValidateToken(token string) error {

	tokenRef, err := jwt.Parse(token, func(t *jwt.Token) (any, error) {

		_, ok := t.Method.(*jwt.SigningMethodHMAC)

		if !ok {
			return "", errors.New("Singed methods not matched")
		}

		return []byte(masterKey), nil
	})

	if err != nil {
		return errors.New("Could not parse the token")
	}

	if !tokenRef.Valid {
		return errors.New("Token is not valid")
	}

	claims, _ := tokenRef.Claims.(jwt.MapClaims)

	email := claims["email"].(string)

	fmt.Println("Email: ", email)

	return nil

}
