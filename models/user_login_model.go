package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type UserLoginEntity struct {
	ID             primitive.ObjectID `bson:"_id,omitempty"`
	Username       string             `bson:"username"`
	Email          string             `bson:"email"`
	HashedPassword string             `bson:"hashedPassword"`
	Password       string             `bson:"password"`
	CreatedAt      time.Time          `bson:"createdAt"`
	UpdatedAt      time.Time          `bson:"updatedAt"`
}

type UserRegisterDataModel struct {
	Username       string `bson:"username"`
	Email          string `bson:"email"`
	HashedPassword string `bson:"hashedPassword"`
	Password       string `bson:"password"`
}

type UserLoginDataModel struct {
	UsernameOrEmail string `bson:"usernameOrEmail"`
	Password        string `bson:"password"`
}
