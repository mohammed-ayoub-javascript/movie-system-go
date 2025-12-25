package model

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type User struct {
	ID             bson.ObjectID `bson:"_id,omitempty" json:"_id,omitempty"`
	UserID         string        `json:"user_id" bson:"user_id"`
	Email          string        `bson:"email" json:"email" validate:"required,email"`
	Password       string        `bson:"password" json:"password" validate:"required,min=6"`
	FirstName      string        `bson:"first_name" json:"first_name" validate:"required"`
	Role           string        `bson:"role" json:"role" validate:"required,oneof=admin user"`
	CreatedAT      time.Time     `bson:"created_at" json:"created_at"`
	UpdatedAt      time.Time     `bson:"updated_at" json:"updated_at"`
	Token          string        `bson:"token,omitempty" json:"token,omitempty"`
	RefereshToken  string        `bson:"refresh_token,omitempty" json:"refresh_token,omitempty"`
	FaviriteGenres []Genre       `bson:"favorite_genres" json:"favorite_genres"`
}

type UserLogin struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=6"`
}

type UserResponse struct {
	UserId          string  `json:"user_id"`
	FirstName       string  `json:"first_name"`
	LastName        string  `json:"last_name"`
	Email           string  `json:"email"`
	Role            string  `json:"role"`
	Token           string  `json:"token"`
	RefreshToken    string  `json:"refresh_token"`
	FavouriteGenres []Genre `json:"favourite_genres"`
}
