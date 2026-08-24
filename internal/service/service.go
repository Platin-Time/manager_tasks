package service

import (
	"context"
	"errors"
	"log"
	"os"
	"prod/internal/models"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/joho/godotenv"
	"golang.org/x/crypto/bcrypt"
)




func (s *DataStore) Register(ctx context.Context, email string, password string) (int, error) {
	if strings.Contains(email, "@") != true{
		return 0, errors.New("invalid email")
	}

	if len(password) < 8{
		return 0, errors.New("The password must have 8 or more characters")
	}

	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return 0, err
	}

	id, err := s.Reg(ctx, email, string(bytes)); if err != nil{
		return 0, err
	} 

	log.Println(string(bytes))
	return id, nil
}

func (s *DataStore) Login(ctx context.Context, email string, password string) (string, error) {
	exists, id, err := s.Loging(ctx, email); if err != nil{
		return "", err
	} 
	exist := CheckPass(password, exists)

	if !exist{
		return "", errors.New("user doesn't exists")
	}
	err = godotenv.Load(); if err != nil{
		return "", err
	}
	jwt_k := os.Getenv("JWT_KEY")
	if jwt_k == ""{
		return "", errors.New("error with load .env")
	}

	token, err := CreateToken(id, email, jwt_k); if err != nil{
		return "", err
	}
	return token, nil
}

func CreateToken(id int , username string, key string) (string, error) {
	// Создаем полезную нагрузку (claims)
	claims := jwt.MapClaims{
		"id": 		id,
		"username": username,
		"exp":      time.Now().Add(time.Hour * 24).Unix(), // Время жизни токена — 24 часа
		"iat":      time.Now().Unix(),                     // Время создания
	}

	// Создаем токен с алгоритмом подписи HS256
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	secretKey := []byte(key)
	// Подписываем токен нашим секретным ключом
	tokenString, err := token.SignedString(secretKey)
	if err != nil {
		return "", err
	}

	return tokenString, nil
}


// 2. Переписываем функцию верификации:
func VerifyToken(tokenString string) (*models.AppClaims, error) {
	_ = godotenv.Load() 
	
	jwt_k := os.Getenv("JWT_KEY")
	if jwt_k == "" {
		return nil, errors.New("error with load .env")
	}
	claims := &models.AppClaims{}

	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("неожиданный метод подписи")
		}
		return []byte(jwt_k), nil
	})

	if err != nil {
		return nil, err
	}

	if token.Valid {
		return claims, nil
	}

	return nil, errors.New("невалидный токен")
}


func CheckPass(pass, hash string) bool{
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(pass))
	return err == nil

}

func ParseToken(tokenStr, secretKey string) (*models.AppClaims, error) {
    token, err := jwt.ParseWithClaims(tokenStr, &models.AppClaims{}, func(token *jwt.Token) (interface{}, error) {
        return secretKey, nil
    })

    if err != nil {
        return nil, err
    }

    if claims, ok := token.Claims.(*models.AppClaims); ok && token.Valid {
        return claims, nil
    }

    return nil, jwt.ErrSignatureInvalid
}
