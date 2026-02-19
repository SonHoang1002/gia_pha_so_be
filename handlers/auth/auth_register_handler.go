package auth

import (
	"ALL_IN_PROJECT/config"
	"ALL_IN_PROJECT/models"
	"ALL_IN_PROJECT/service"
	"ALL_IN_PROJECT/utils"
	"ALL_IN_PROJECT/validators"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"golang.org/x/crypto/bcrypt"
)

func Register(c *gin.Context) {
	body := c.Request.Body
	fmt.Println("Register body: ", body)
	c.Header("Content-Type", "application/json")

	// 2. VALIDATE - Kiểm tra dữ liệu đầu vào
	var userRegisterDataModel models.UserRegisterDataModel
	err := json.NewDecoder(body).Decode(&userRegisterDataModel)
	if err != nil {
		utils.ResponseError(c, http.StatusUnprocessableEntity, err.Error())
		return
	}
	// Validate
	validateUsername := validators.CheckValidUsername(userRegisterDataModel.Username)
	if validateUsername.IsValid == false {
		utils.ResponseError(c, http.StatusBadRequest, validateUsername.Message)
		return
	}
	validatePhone := validators.CheckValidPhone(userRegisterDataModel.Phone)
	if validatePhone.IsValid == false {
		utils.ResponseError(c, http.StatusBadRequest, validatePhone.Message)
		return
	}
	validateEmail := validators.CheckValidEmail(userRegisterDataModel.Email)
	if validateEmail.IsValid == false {
		utils.ResponseError(c, http.StatusBadRequest, validateEmail.Message)
		return
	}
	validatePassword := validators.CheckValidPassword(userRegisterDataModel.Password)
	if validatePassword.IsValid == false {
		utils.ResponseError(c, http.StatusBadRequest, validatePassword.Message)
		return
	}

	// 3. DATABASE - Kết nối DB
	client, ctx, cancel, err := config.ConnectDB()
	if err != nil {
		utils.ResponseError(c, http.StatusInternalServerError, err.Error())
		return
	}
	defer config.DisconnectDB(client, ctx, cancel)

	existingUser, err := service.FindOne(
		client,
		*ctx,
		"demo",
		"user",
		bson.M{"$or": []bson.M{
			{"email": userRegisterDataModel.Email},
			{"username": userRegisterDataModel.Username},
		}},
	)

	if err == nil && existingUser != nil {
		utils.ResponseError(c, http.StatusUnprocessableEntity, "Username or email already exists")
		return
	}

	// 5. PREPARE DATA - Chuẩn bị dữ liệu trước khi insert
	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(userRegisterDataModel.Password), bcrypt.DefaultCost)
	if err != nil {
		utils.ResponseError(c, http.StatusInternalServerError, "Error processing password")
		return
	}

	// Tạo user mới với đầy đủ thông tin
	newUserCreateModel :=
		utils.ParsingRegisterDataToUserData(userRegisterDataModel, string(hashedPassword))

	// 6. INSERT - Thêm user mới vào database
	insertedId, err := service.InsertOne(client, *ctx, "demo", "user", newUserCreateModel)
	if err != nil {
		utils.ResponseError(c, http.StatusInternalServerError, err.Error())
		return
	}

	// 7. RESPONSE - Trả về kết quả thành công
	response := map[string]interface{}{
		"data": map[string]interface{}{
			"id":        insertedId,
			"uid":       newUserCreateModel.UId,
			"username":  newUserCreateModel.Username,
			"email":     newUserCreateModel.Email,
			"createdAt": time.Now(),
		},
	}
	utils.ResponseSuccess(c, http.StatusOK, response)
	return
}
