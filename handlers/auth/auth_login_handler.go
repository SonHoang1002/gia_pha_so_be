package auth

import (
	"ALL_IN_PROJECT/config"
	"ALL_IN_PROJECT/models"
	"ALL_IN_PROJECT/models/user"
	"ALL_IN_PROJECT/service"
	"ALL_IN_PROJECT/utils"
	"ALL_IN_PROJECT/validators"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

func Login(c *gin.Context) {
	body := c.Request.Body
	// 1. Parse request
	var req models.UserLoginDataModel
	if err := json.NewDecoder(body).Decode(&req); err != nil {
		utils.ResponseError(c, http.StatusBadRequest, "Invalid request")
		return
	}

	// 2. Validate
	validatePhoneOrEmail := validators.CheckValidPhoneOrEmailDetail(req.PhoneOrEmail)
	if validatePhoneOrEmail.IsValid == false {
		utils.ResponseError(c, http.StatusBadRequest, validatePhoneOrEmail.Message)
	}

	validatePassword := validators.CheckValidPassword(req.Password)
	if validatePassword.IsValid == false {
		utils.ResponseError(c, http.StatusBadRequest, validatePassword.Message)
	}

	// 3. Connect DB
	client, ctx, cancel, err := config.ConnectDB()
	if err != nil {
		utils.ResponseError(c, http.StatusInternalServerError, "Database error")
		return
	}
	defer config.DisconnectDB(client, ctx, cancel)

	// 4. Find user
	var userEntity user.UserEntity
	resultFind, err := service.FindOne(client, *ctx, "demo", "user",
		bson.M{"$or": []bson.M{
			{"email": req.PhoneOrEmail},
			{"phone": req.PhoneOrEmail},
		}},
	)
	err = resultFind.Decode(&userEntity)

	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			utils.ResponseError(c, http.StatusUnauthorized, "Invalid credentials")
			return
		}
		utils.ResponseError(c, http.StatusInternalServerError, "Database error")
		return
	}

	// 7. Success response
	utils.ResponseSuccess(c, http.StatusOK, map[string]interface{}{
		"user": userEntity,
	})
}
