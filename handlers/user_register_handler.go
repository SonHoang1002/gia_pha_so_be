package handlers

import (
	"ALL_IN_PROJECT/config"
	"ALL_IN_PROJECT/models"
	"ALL_IN_PROJECT/service"
	"ALL_IN_PROJECT/validators"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"golang.org/x/crypto/bcrypt"
)

func Register(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Register body: ", r.Body)
	// 1. SETUP - Cấu hình response
	w.Header().Set("Content-Type", "application/json")

	// 2. VALIDATE - Kiểm tra dữ liệu đầu vào
	var userRegisterDataModel models.UserRegisterDataModel
	err := json.NewDecoder(r.Body).Decode(&userRegisterDataModel)
	if err != nil {
		http.Error(w, "Invalid request body: "+err.Error(), http.StatusBadRequest)
		return
	}

	// Validate email/username và password
	validationResult := validators.ValidateEmailAndUsernameAndPasswordDetail(
		userRegisterDataModel.Email,
		userRegisterDataModel.Username,
		userRegisterDataModel.Password,
	)

	if !validationResult.IsValid {
		http.Error(w, validationResult.Message, http.StatusBadRequest)
		return
	}

	// 3. DATABASE - Kết nối DB
	client, ctx, cancel, err := config.ConnectDB()
	if err != nil {
		http.Error(w, "Database connection failed: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer config.DisconnectDB(client, ctx, cancel)

	existingUser, err := service.FindOne(
		client,
		*ctx,
		"demo",
		"userlogin",
		bson.M{"$or": []bson.M{
			{"email": userRegisterDataModel.Email},
			{"username": userRegisterDataModel.Username},
		}},
	)

	if err == nil && existingUser != nil {
		http.Error(w, "Username or email already exists", http.StatusConflict)
		return
	}

	// 5. PREPARE DATA - Chuẩn bị dữ liệu trước khi insert
	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(userRegisterDataModel.Password), bcrypt.DefaultCost)
	if err != nil {
		http.Error(w, "Error processing password", http.StatusInternalServerError)
		return
	}

	// Tạo user mới với đầy đủ thông tin
	newUserEntity := models.UserLoginEntity{
		Username:       userRegisterDataModel.Username,
		HashedPassword: string(hashedPassword),
		Email:          userRegisterDataModel.Email,
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	// 6. INSERT - Thêm user mới vào database
	insertedId, err := service.InsertOne(client, *ctx, "demo", "userlogin", newUserEntity)
	if err != nil {
		http.Error(w, "Failed to create user: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// 7. RESPONSE - Trả về kết quả thành công
	response := map[string]interface{}{
		"success": true,
		"message": "User created successfully",
		"data": map[string]interface{}{
			"id":        insertedId,
			"username":  newUserEntity.Username,
			"email":     newUserEntity.Email,
			"createdAt": time.Now(),
		},
	}

	json.NewEncoder(w).Encode(response)
}
