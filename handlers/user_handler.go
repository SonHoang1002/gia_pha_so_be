package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"ALL_IN_PROJECT/config"
	"ALL_IN_PROJECT/models"
	"ALL_IN_PROJECT/service"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// ==================== CRUD BASIC ====================

// CreateMember - Tạo member mới
func CreateMember(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// 2. Parse request body
	var member models.Member
	err := json.NewDecoder(r.Body).Decode(&member)
	if err != nil {
		http.Error(w, "Invalid request body: "+err.Error(), http.StatusBadRequest)
		return
	}

	// 3. Validate required fields
	if member.RealName == "" {
		http.Error(w, "Real name is required", http.StatusBadRequest)
		return
	}
	if member.Gender == "" {
		http.Error(w, "Gender is required", http.StatusBadRequest)
		return
	}
	if member.Birthday == "" {
		http.Error(w, "Birthday is required", http.StatusBadRequest)
		return
	}

	if member.Phone == "" {
		http.Error(w, "Phone is required", http.StatusBadRequest)
		return
	}

	// 4. Connect DB
	client, ctx, cancel, err := config.ConnectDB()
	if err != nil {
		http.Error(w, "Database connection failed", http.StatusInternalServerError)
		return
	}
	defer config.DisconnectDB(client, ctx, cancel)

	// 5. Set metadata
	member.ID = primitive.NewObjectID()
	member.IdLogin = userID
	member.CreatedBy = member.IdLogin
	member.UpdatedBy = member.IdLogin
	member.CreatedAt = time.Now()
	member.UpdatedAt = time.Now()
	member.DeletedAt = nil

	// 6. Insert to database
	result, err := service.InsertOne(client, *ctx, "demo", "members", member)
	if err != nil {
		http.Error(w, "Failed to create member: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// 7. Response
	response := map[string]interface{}{
		"success": true,
		"message": "Member created successfully",
		"data": map[string]interface{}{
			"id":       member.ID.Hex(),
			"member":   member,
			"inserted": result,
		},
	}
	json.NewEncoder(w).Encode(response)
}

// GetMemberByID - Lấy member theo ID
func GetMemberByID(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// 1. Get user ID from context
	userID, err := middleware.GetUserIDFromContext(r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// 2. Get member ID from URL
	vars := mux.Vars(r)
	memberID, err := primitive.ObjectIDFromHex(vars["id"])
	if err != nil {
		http.Error(w, "Invalid member ID", http.StatusBadRequest)
		return
	}

	// 3. Connect DB
	client, ctx, cancel, err := config.ConnectDB()
	if err != nil {
		http.Error(w, "Database connection failed", http.StatusInternalServerError)
		return
	}
	defer config.DisconnectDB(client, ctx, cancel)

	// 4. Find member
	var member models.Member
	err = service.FindOne(client, *ctx, "demo", "members", bson.M{"_id": memberID}).Decode(&member)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			http.Error(w, "Member not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Database error: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// 5. Check permission
	if !member.IsPublic && member.IdLogin != userID {
		// Check if user is in viewers list
		canView := false
		for _, viewer := range member.Viewers {
			if viewer == userID {
				canView = true
				break
			}
		}
		if !canView {
			http.Error(w, "You don't have permission to view this member", http.StatusForbidden)
			return
		}
	}

	// 6. Response
	response := map[string]interface{}{
		"success": true,
		"data":    member,
	}
	json.NewEncoder(w).Encode(response)
}

// UpdateMember - Cập nhật member
func UpdateMember(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// 1. Get user ID from context
	userID, err := middleware.GetUserIDFromContext(r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// 2. Get member ID from URL
	vars := mux.Vars(r)
	memberID, err := primitive.ObjectIDFromHex(vars["id"])
	if err != nil {
		http.Error(w, "Invalid member ID", http.StatusBadRequest)
		return
	}

	// 3. Parse update data
	var updateData map[string]interface{}
	err = json.NewDecoder(r.Body).Decode(&updateData)
	if err != nil {
		http.Error(w, "Invalid request body: "+err.Error(), http.StatusBadRequest)
		return
	}

	// 4. Connect DB
	client, ctx, cancel, err := config.ConnectDB()
	if err != nil {
		http.Error(w, "Database connection failed", http.StatusInternalServerError)
		return
	}
	defer config.DisconnectDB(client, ctx, cancel)

	// 5. Check if member exists and user has permission
	var member models.Member
	err = service.FindOne(client, *ctx, "demo", "members", bson.M{"_id": memberID}).Decode(&member)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			http.Error(w, "Member not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Database error: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// 6. Check edit permission
	if member.IdLogin != userID {
		canEdit := false
		for _, editor := range member.Editors {
			if editor == userID {
				canEdit = true
				break
			}
		}
		if !canEdit {
			http.Error(w, "You don't have permission to edit this member", http.StatusForbidden)
			return
		}
	}

	// 7. Prepare update
	updateData["updatedAt"] = time.Now()
	updateData["updatedBy"] = userID
	update := bson.M{"$set": updateData}

	// 8. Update
	result, err := service.UpdateOne(client, *ctx, "demo", "members", bson.M{"_id": memberID}, update)
	if err != nil {
		http.Error(w, "Failed to update member: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// 9. Response
	response := map[string]interface{}{
		"success":  true,
		"message":  "Member updated successfully",
		"modified": result.ModifiedCount,
	}
	json.NewEncoder(w).Encode(response)
}

// DeleteMember - Xóa member (soft delete)
func DeleteMember(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// 1. Get user ID from context
	userID, err := middleware.GetUserIDFromContext(r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// 2. Get member ID from URL
	vars := mux.Vars(r)
	memberID, err := primitive.ObjectIDFromHex(vars["id"])
	if err != nil {
		http.Error(w, "Invalid member ID", http.StatusBadRequest)
		return
	}

	// 3. Connect DB
	client, ctx, cancel, err := config.ConnectDB()
	if err != nil {
		http.Error(w, "Database connection failed", http.StatusInternalServerError)
		return
	}
	defer config.DisconnectDB(client, ctx, cancel)

	// 4. Check permission (only creator can delete)
	var member models.Member
	err = service.FindOne(client, *ctx, "demo", "members", bson.M{"_id": memberID}).Decode(&member)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			http.Error(w, "Member not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Database error: "+err.Error(), http.StatusInternalServerError)
		return
	}

	if member.IdLogin != userID {
		http.Error(w, "You don't have permission to delete this member", http.StatusForbidden)
		return
	}

	// 5. Soft delete
	now := time.Now()
	update := bson.M{
		"$set": bson.M{
			"deletedAt": now,
			"updatedAt": now,
			"updatedBy": userID,
			"status":    "deleted",
		},
	}

	result, err := service.UpdateOne(client, *ctx, "demo", "members", bson.M{"_id": memberID}, update)
	if err != nil {
		http.Error(w, "Failed to delete member: "+err.Error(), http.StatusInternalServerError)
		return
	}

	response := map[string]interface{}{
		"success": true,
		"message": "Member deleted successfully",
	}
	json.NewEncoder(w).Encode(response)
}

// ==================== LIST & SEARCH ====================

// GetAllMembers - Lấy tất cả members mà user có quyền xem
func GetAllMembers(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// 1. Get user ID from context
	userID, err := middleware.GetUserIDFromContext(r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// 2. Get query params
	page := getQueryInt(r, "page", 1)
	limit := getQueryInt(r, "limit", 20)
	search := r.URL.Query().Get("search")

	// 3. Connect DB
	client, ctx, cancel, err := config.ConnectDB()
	if err != nil {
		http.Error(w, "Database connection failed", http.StatusInternalServerError)
		return
	}
	defer config.DisconnectDB(client, ctx, cancel)

	// 4. Build filter
	filter := bson.M{
		"deletedAt": nil, // Không lấy members đã xóa
		"$or": []bson.M{
			{"isPublic": true},
			{"idLogin": userID},
			{"viewers": bson.M{"$in": []primitive.ObjectID{userID}}},
		},
	}

	// Thêm search nếu có
	if search != "" {
		filter["$and"] = []bson.M{
			filter,
			{
				"$or": []bson.M{
					{"realName": bson.M{"$regex": search, "$options": "i"}},
					{"nickname": bson.M{"$regex": search, "$options": "i"}},
					{"phone": bson.M{"$regex": search, "$options": "i"}},
				},
			},
		}
	}

	// 5. Get total count
	total, err := service.CountDocuments(client, *ctx, "demo", "members", filter)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// 6. Find with pagination
	skip := (page - 1) * limit
	opts := options.Find().
		SetSkip(int64(skip)).
		SetLimit(int64(limit)).
		SetSort(bson.D{{Key: "createdAt", Value: -1}})

	cursor, err := service.Find(client, *ctx, "demo", "members", filter, opts)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer cursor.Close(*ctx)

	// 7. Decode results
	var members []models.Member
	if err = cursor.All(*ctx, &members); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// 8. Response
	response := map[string]interface{}{
		"success": true,
		"data": map[string]interface{}{
			"members": members,
			"pagination": map[string]interface{}{
				"page":       page,
				"limit":      limit,
				"total":      total,
				"totalPages": (total + int64(limit) - 1) / int64(limit),
			},
		},
	}
	json.NewEncoder(w).Encode(response)
}

// GetMyFamily - Lấy tất cả members trong gia đình của user
func GetMyFamily(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// 1. Get user ID from context
	userID, err := middleware.GetUserIDFromContext(r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// 2. Connect DB
	client, ctx, cancel, err := config.ConnectDB()
	if err != nil {
		http.Error(w, "Database connection failed", http.StatusInternalServerError)
		return
	}
	defer config.DisconnectDB(client, ctx, cancel)

	// 3. Find user's own member profile
	var myMember models.Member
	err = service.FindOne(client, *ctx, "demo", "members", bson.M{"idLogin": userID}).Decode(&myMember)
	if err != nil {
		// User chưa có profile, trả về empty list
		response := map[string]interface{}{
			"success": true,
			"data":    []models.Member{},
		}
		json.NewEncoder(w).Encode(response)
		return
	}

	// 4. Get all family members (parents, siblings, spouse, children)
	familyIDs := []primitive.ObjectID{myMember.ID}
	familyIDs = append(familyIDs, myMember.Parents...)
	familyIDs = append(familyIDs, myMember.Siblings...)
	familyIDs = append(familyIDs, myMember.Spouse...)
	familyIDs = append(familyIDs, myMember.Children...)

	filter := bson.M{
		"_id":       bson.M{"$in": familyIDs},
		"deletedAt": nil,
	}

	cursor, err := service.Find(client, *ctx, "demo", "members", filter, nil)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer cursor.Close(*ctx)

	var family []models.Member
	if err = cursor.All(*ctx, &family); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	response := map[string]interface{}{
		"success": true,
		"data":    family,
	}
	json.NewEncoder(w).Encode(response)
}

// ==================== FAMILY RELATIONSHIPS ====================

// AddParent - Thêm cha/mẹ
func AddParent(w http.ResponseWriter, r *http.Request) {
	updateRelationship(w, r, "parents", "add")
}

// RemoveParent - Xóa cha/mẹ
func RemoveParent(w http.ResponseWriter, r *http.Request) {
	updateRelationship(w, r, "parents", "remove")
}

// AddChild - Thêm con
func AddChild(w http.ResponseWriter, r *http.Request) {
	updateRelationship(w, r, "children", "add")
}

// RemoveChild - Xóa con
func RemoveChild(w http.ResponseWriter, r *http.Request) {
	updateRelationship(w, r, "children", "remove")
}

// AddSibling - Thêm anh/chị/em
func AddSibling(w http.ResponseWriter, r *http.Request) {
	updateRelationship(w, r, "siblings", "add")
}

// RemoveSibling - Xóa anh/chị/em
func RemoveSibling(w http.ResponseWriter, r *http.Request) {
	updateRelationship(w, r, "siblings", "remove")
}

// AddSpouse - Thêm vợ/chồng
func AddSpouse(w http.ResponseWriter, r *http.Request) {
	updateRelationship(w, r, "spouse", "add")
}

// RemoveSpouse - Xóa vợ/chồng
func RemoveSpouse(w http.ResponseWriter, r *http.Request) {
	updateRelationship(w, r, "spouse", "remove")
}

// Helper function for relationship updates
func updateRelationship(w http.ResponseWriter, r *http.Request, relation string, action string) {
	w.Header().Set("Content-Type", "application/json")

	// 1. Get user ID from context
	userID, err := middleware.GetUserIDFromContext(r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// 2. Get member ID from URL
	vars := mux.Vars(r)
	memberID, err := primitive.ObjectIDFromHex(vars["id"])
	if err != nil {
		http.Error(w, "Invalid member ID", http.StatusBadRequest)
		return
	}

	// 3. Parse request body
	var req struct {
		RelativeID string `json:"relativeId"`
	}
	err = json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	relativeID, err := primitive.ObjectIDFromHex(req.RelativeID)
	if err != nil {
		http.Error(w, "Invalid relative ID", http.StatusBadRequest)
		return
	}

	// 4. Connect DB
	client, ctx, cancel, err := config.ConnectDB()
	if err != nil {
		http.Error(w, "Database connection failed", http.StatusInternalServerError)
		return
	}
	defer config.DisconnectDB(client, ctx, cancel)

	// 5. Check permission
	var member models.Member
	err = service.FindOne(client, *ctx, "demo", "members", bson.M{"_id": memberID}).Decode(&member)
	if err != nil {
		http.Error(w, "Member not found", http.StatusNotFound)
		return
	}

	if member.IdLogin != userID {
		http.Error(w, "Permission denied", http.StatusForbidden)
		return
	}

	// 6. Update relationship
	var update bson.M
	if action == "add" {
		update = bson.M{"$addToSet": bson.M{relation: relativeID}}
	} else {
		update = bson.M{"$pull": bson.M{relation: relativeID}}
	}

	// Thêm metadata
	update["$set"] = bson.M{
		"updatedAt": time.Now(),
		"updatedBy": userID,
	}

	_, err = service.UpdateOne(client, *ctx, "demo", "members", bson.M{"_id": memberID}, update)
	if err != nil {
		http.Error(w, "Failed to update relationship: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// 7. Update bidirectional relationship if needed
	if relation == "parents" || relation == "children" {
		// Update child/parent relationship
		var reverseRelation string
		var reverseUpdate bson.M

		if relation == "parents" {
			reverseRelation = "children"
		} else {
			reverseRelation = "parents"
		}

		if action == "add" {
			reverseUpdate = bson.M{
				"$addToSet": bson.M{reverseRelation: memberID},
				"$set":      bson.M{"updatedAt": time.Now()},
			}
		} else {
			reverseUpdate = bson.M{
				"$pull": bson.M{reverseRelation: memberID},
				"$set":  bson.M{"updatedAt": time.Now()},
			}
		}

		service.UpdateOne(client, *ctx, "demo", "members", bson.M{"_id": relativeID}, reverseUpdate)
	}

	response := map[string]interface{}{
		"success":  true,
		"message":  "Relationship updated successfully",
		"relation": relation,
		"action":   action,
	}
	json.NewEncoder(w).Encode(response)
}

// ==================== PERMISSIONS ====================

// AddViewer - Thêm người xem
func AddViewer(w http.ResponseWriter, r *http.Request) {
	updatePermission(w, r, "viewers", "add")
}

// RemoveViewer - Xóa người xem
func RemoveViewer(w http.ResponseWriter, r *http.Request) {
	updatePermission(w, r, "viewers", "remove")
}

// AddEditor - Thêm người sửa
func AddEditor(w http.ResponseWriter, r *http.Request) {
	updatePermission(w, r, "editors", "add")
}

// RemoveEditor - Xóa người sửa
func RemoveEditor(w http.ResponseWriter, r *http.Request) {
	updatePermission(w, r, "editors", "remove")
}

// Helper function for permission updates
func updatePermission(w http.ResponseWriter, r *http.Request, permission string, action string) {
	w.Header().Set("Content-Type", "application/json")

	// 1. Get user ID from context
	userID, err := middleware.GetUserIDFromContext(r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// 2. Get member ID from URL
	vars := mux.Vars(r)
	memberID, err := primitive.ObjectIDFromHex(vars["id"])
	if err != nil {
		http.Error(w, "Invalid member ID", http.StatusBadRequest)
		return
	}

	// 3. Parse request body
	var req struct {
		UserID string `json:"userId"`
	}
	err = json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	targetUserID, err := primitive.ObjectIDFromHex(req.UserID)
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	// 4. Connect DB
	client, ctx, cancel, err := config.ConnectDB()
	if err != nil {
		http.Error(w, "Database connection failed", http.StatusInternalServerError)
		return
	}
	defer config.DisconnectDB(client, ctx, cancel)

	// 5. Check permission (only owner can manage permissions)
	var member models.Member
	err = service.FindOne(client, *ctx, "demo", "members", bson.M{"_id": memberID}).Decode(&member)
	if err != nil {
		http.Error(w, "Member not found", http.StatusNotFound)
		return
	}

	if member.IdLogin != userID {
		http.Error(w, "Only owner can manage permissions", http.StatusForbidden)
		return
	}

	// 6. Update permission
	var update bson.M
	if action == "add" {
		update = bson.M{"$addToSet": bson.M{permission: targetUserID}}
	} else {
		update = bson.M{"$pull": bson.M{permission: targetUserID}}
	}

	update["$set"] = bson.M{
		"updatedAt": time.Now(),
		"updatedBy": userID,
	}

	_, err = service.UpdateOne(client, *ctx, "demo", "members", bson.M{"_id": memberID}, update)
	if err != nil {
		http.Error(w, "Failed to update permission: "+err.Error(), http.StatusInternalServerError)
		return
	}

	response := map[string]interface{}{
		"success":    true,
		"message":    "Permission updated successfully",
		"permission": permission,
		"action":     action,
	}
	json.NewEncoder(w).Encode(response)
}

// ==================== PRIVACY ====================

// TogglePublic - Bật/tắt chế độ công khai
func TogglePublic(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// 1. Get user ID from context
	userID, err := middleware.GetUserIDFromContext(r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// 2. Get member ID from URL
	vars := mux.Vars(r)
	memberID, err := primitive.ObjectIDFromHex(vars["id"])
	if err != nil {
		http.Error(w, "Invalid member ID", http.StatusBadRequest)
		return
	}

	// 3. Parse request body
	var req struct {
		IsPublic bool `json:"isPublic"`
	}
	err = json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// 4. Connect DB
	client, ctx, cancel, err := config.ConnectDB()
	if err != nil {
		http.Error(w, "Database connection failed", http.StatusInternalServerError)
		return
	}
	defer config.DisconnectDB(client, ctx, cancel)

	// 5. Check permission (only owner can change privacy)
	var member models.Member
	err = service.FindOne(client, *ctx, "demo", "members", bson.M{"_id": memberID}).Decode(&member)
	if err != nil {
		http.Error(w, "Member not found", http.StatusNotFound)
		return
	}

	if member.IdLogin != userID {
		http.Error(w, "Only owner can change privacy settings", http.StatusForbidden)
		return
	}

	// 6. Update privacy
	update := bson.M{
		"$set": bson.M{
			"isPublic":  req.IsPublic,
			"updatedAt": time.Now(),
			"updatedBy": userID,
		},
	}

	_, err = service.UpdateOne(client, *ctx, "demo", "members", bson.M{"_id": memberID}, update)
	if err != nil {
		http.Error(w, "Failed to update privacy: "+err.Error(), http.StatusInternalServerError)
		return
	}

	status := "private"
	if req.IsPublic {
		status = "public"
	}

	response := map[string]interface{}{
		"success":  true,
		"message":  "Member is now " + status,
		"isPublic": req.IsPublic,
	}
	json.NewEncoder(w).Encode(response)
}

// ==================== HELPER FUNCTIONS ====================

func getQueryInt(r *http.Request, key string, defaultValue int64) int64 {
	value := r.URL.Query().Get(key)
	if value == "" {
		return defaultValue
	}
	intValue, err := parseInt64(value)
	if err != nil {
		return defaultValue
	}
	return intValue
}

func parseInt64(s string) (int64, error) {
	var i int64
	_, err := fmt.Sscanf(s, "%d", &i)
	return i, err
}
