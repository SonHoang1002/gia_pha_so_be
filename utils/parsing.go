package utils

import (
	"ALL_IN_PROJECT/models"
	"ALL_IN_PROJECT/models/user"
	"math/rand"
	"time"
)

func GeneratedUId() string {
	// trả ra dạng nhuw sau : 5 chữ cái in hoa + 7 chữ số
	const letters = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	const numbers = "0123456789"
	result := make([]byte, 12)

	for i := 0; i < 5; i++ {
		result[i] = letters[rand.Intn(len(letters))]
	}

	// Tạo 7 chữ số ngẫu nhiên
	for i := 5; i < 12; i++ {
		result[i] = numbers[rand.Intn(len(numbers))]
	}

	return string(result)
}

func ParsingRegisterDataToUserData(dataRegister models.UserRegisterDataModel, hashPassword string) user.UserCreateModel {
	return user.UserCreateModel{
		UId:            GeneratedUId(),
		Username:       dataRegister.Username,
		HashedPassword: hashPassword,
		Email:          dataRegister.Email,
		Password:       dataRegister.Password,
		Phone:          dataRegister.Phone,
		Role:           "",
		RealName:       "",
		Gender:         "",
		Birthday:       "",
		BirthPlace:     "",
		Deathday:       "",
		DeathPlace:     "",
		Biography:      "",
		Avatar:         "",
		Address:        "",
		Spouse:         []string{},
		Siblings:       []string{},
		Parents:        []string{},
		Children:       []string{},
		Nationality:    "",
		Ethnicity:      "",
		Religion:       "",
		Profession:     "",
		Education:      "",
		IsPublic:       true,
		Viewers:        []string{},
		CreatedBy:      "",
		UpdatedBy:      "",
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
		DeletedAt:      nil,
		Notes:          "",
		Tags:           []string{},
	}
}
