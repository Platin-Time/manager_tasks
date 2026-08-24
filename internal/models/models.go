package models

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type Stat string

const (
	Todo   Stat = "TODO"
	Inprog Stat = "IN PROGRESS"
	Done   Stat = "DONE"
)

type User struct {
	ID            	int 		`json:"id" db:"id"`
	Email         	string 		`json:"email" db:"email"`
	Password_hash 	string 		`json:"password_hash" db:"password_hash"`
	Created_at    	time.Time 	`json:"created_at" db:"created_at"`
	Updated_at		time.Time  	`json:"updated_at" db:"updated_at"`
}

type Task struct {
	ID          int 		`json:"id" db:"id"`
	User_id 	int 		`json:"user_id" db:"user_id"`
	Title 		string 		`json:"title" db:"title"`
	Description string 		`json:"description" db:"description"`
	Status		Stat 		`json:"status" db:"status"`
	Created_at  time.Time 	`json:"created_at" db:"created_at"`
	Updated_at	time.Time  	`json:"updated_at" db:"updated_at"`
}

type TaskList struct {
	ID          int 		`json:"id" db:"id"`
	Title 		string 		`json:"title" db:"title"`
	Description string 		`json:"description" db:"description"`
	Status		Stat 		`json:"status" db:"status"`
}


type TaskListe struct {
	Items       []TaskList 	`json:"items"`
}




type Taskreq struct{
	Title 		string 		`json:"title" db:"title"`
	Description Stat 		`json:"description" db:"description"`
	Status		Stat 		`json:"status" db:"status"`
}

type TaskStatUp struct{
	Status		Stat 		`json:"status" db:"status"`
}



type ErrorResponse struct{
	Error string `json:"error"`
}

type RegLogin struct{
	Email string `json:"email"`
	Password string `json:"password"`
}

type RegRes struct{
	Id int `json:"id"`
	Email string `json:"email"`
}

type LogRes struct{
	Token string `json:"access_token"`
}


type AppClaims struct {
    UserID   int    `json:"id"`
    Username string `json:"username"`
    jwt.RegisteredClaims
}