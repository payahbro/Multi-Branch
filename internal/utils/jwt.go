package utils

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type Claims struct {
	UserID   uuid.UUID
	Email    string
	Role     string
	BranchID uuid.UUID
	jwt.RegisteredClaims
}

//  1. ambil expired hours dari .env
//  2. tentukan payload
//  3. bungkus payload dan header
//  4. buat jwt utuh (header,paylaod, signature)
//     signature = header + paylaod + secret key
func GenerateToken(userID uuid.UUID, email string, role string, branchID uuid.UUID) (string, error) {
	// 1
	expiredHours, _ := strconv.Atoi(os.Getenv("JWT_EXPIRED_HOURS"))

	// 2
	claims := Claims{
		UserID:   userID,
		Email:    email,
		Role:     role,
		BranchID: branchID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour * time.Duration(expiredHours))),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	// 3
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// 4
	return token.SignedString([]byte(os.Getenv("JWT_SECRET")))
}

// 1. validasi token
// 2. didalam callback function, cek algoritma signature (HMAC)
// 3. jika siganture sesuai, return secret key
// 4. exit callback
// 5. ambil payloadnya dan return jika valid
func ValidateToken(tokenString string) (*Claims, error) {
	// 1
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		// 2
		_, ok := token.Method.(*jwt.SigningMethodHMAC)
		if !ok {
			return nil, fmt.Errorf("unexpected signing method")
		}
		// 3
		return []byte(os.Getenv("JWT_SECRET")), nil

		// 4
	})

	if err != nil {
		return nil, err
	}

	// 5
	claims, ok := token.Claims.(*Claims)
	if ok && token.Valid {
		return claims, nil
	}

	return nil, errors.New("invalid token")
}
