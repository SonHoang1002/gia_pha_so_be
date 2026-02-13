package handlers

import (
	"ALL_IN_PROJECT/config"
	"ALL_IN_PROJECT/models"
	"ALL_IN_PROJECT/service"
	"ALL_IN_PROJECT/validators"
	"encoding/json"
	"errors"
	"net/http"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"golang.org/x/crypto/bcrypt"
	"golang.org/x/crypto/nacl/auth"
)

func Login(w http.ResponseWriter, r *http.Request) {
	// 1. Parse request
	var req models.UserLoginDataModel
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, "Invalid request", http.StatusBadRequest)
		return
	}

	// 2. Validate
	if result := validators.ValidateUsernameOrEmailAndPasswordDetail(req.UsernameOrEmail, req.Password); !result.IsValid {
		respondError(w, result.Message, http.StatusBadRequest)
		return
	}

	// 3. Connect DB
	client, ctx, cancel, err := config.ConnectDB()
	if err != nil {
		respondError(w, "Database error", http.StatusInternalServerError)
		return
	}
	defer config.DisconnectDB(client, ctx, cancel)

	// 4. Find user
	var user models.UserLoginEntity
	resultFind, err := service.FindOne(client, *ctx, "demo", "userlogin",
		bson.M{"$or": []bson.M{
			{"email": req.UsernameOrEmail},
			{"username": req.UsernameOrEmail},
		}},
	)
	err = resultFind.Decode(&user)

	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			respondError(w, "Invalid credentials", http.StatusUnauthorized)
			return
		}
		respondError(w, "Database error", http.StatusInternalServerError)
		return
	}

	// 6. Generate token
	token, abc := auth.GenerateToken(user.ID.Hex(), user.Email)

	// 7. Success response
	respondSuccess(w, "Login successful", map[string]interface{}{
		"user":  user,
		"token": token,
	})
}

// Helper functions
func respondError(w http.ResponseWriter, message string, code int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": false,
		"error":   message,
	})
}

func respondSuccess(w http.ResponseWriter, message string, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": message,
		"data":    data,
	})
}
