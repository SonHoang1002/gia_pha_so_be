package handlers

import (
	"ALL_IN_PROJECT/config"
	"ALL_IN_PROJECT/models/user"
	"ALL_IN_PROJECT/service"
	"ALL_IN_PROJECT/utils"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

func GetMemberByUID(c *gin.Context) {
	userUID := c.Param("uid")
	// 3. Connect DB
	client, ctx, cancel, err := config.ConnectDB()
	if err != nil {
		utils.ResponseError(c, http.StatusInternalServerError, "Database connection failed")
		return
	}
	defer config.DisconnectDB(client, ctx, cancel)

	// 4. Find member
	var member user.UserEntity
	resultFindOne, errFind := service.FindOne(client, *ctx, "demo", "user", bson.M{"uid": userUID})
	if errFind != nil {
		if errors.Is(errFind, mongo.ErrNoDocuments) {
			utils.ResponseError(c, http.StatusNotFound, "Member not found")
			return
		}
		utils.ResponseError(c, http.StatusInternalServerError, "Database error: "+errFind.Error())
		return
	}
	err = resultFindOne.Decode(&member)
	if err != nil {
		utils.ResponseError(c, http.StatusUnprocessableEntity, "Parsing error: "+err.Error())
		return
	}

	//// 5. Check permission
	//if !member.IsPublic && member.UId != userUID {
	//	canView := false
	//	for _, viewer := range member.Viewers {
	//		if viewer == userUID {
	//			canView = true
	//			break
	//		}
	//	}
	//	if !canView {
	//		utils.ResponseError(c, http.StatusForbidden, "You don't have permission to view this member")
	//		return
	//	}
	//}

	// 6. Success response
	utils.ResponseSuccess(c, http.StatusOK, member)
}

func UpdateMemberByUId(c *gin.Context) {
	body := c.Request.Body
	fmt.Println("UpdateMemberByUId: ", body)
	var updateData user.UserInitDataModel
	if err := c.ShouldBindJSON(&updateData); err != nil {
		utils.ResponseError(c, http.StatusBadRequest, "Invalid request body: "+err.Error())
		return
	}

	// 4. Connect DB
	client, ctx, cancel, err := config.ConnectDB()
	if err != nil {
		utils.ResponseError(c, http.StatusInternalServerError, "Database connection failed")
		return
	}
	defer config.DisconnectDB(client, ctx, cancel)

	// 5. Check if member exists and user has permission

	_, errFind := service.FindOne(client, *ctx, "demo", "user", bson.M{"uid": updateData.UId})
	if errFind != nil {
		if errors.Is(errFind, mongo.ErrNoDocuments) {
			utils.ResponseError(c, http.StatusNotFound, "Member not found")
			return
		}
		utils.ResponseError(c, http.StatusInternalServerError, "Database error")
		return
	}
	// 6. Check permission (only owner can update)
	//if existingMember.IdLogin != userID {
	//	utils.ResponseError(c, http.StatusForbidden, "You don't have permission to update this member")
	//	return
	//}

	// 7. Prepare update data
	update := bson.M{}
	update["role"] = updateData.Role
	update["realName"] = updateData.RealName
	update["gender"] = updateData.Gender
	update["birthday"] = updateData.Birthday
	update["deathday"] = updateData.Deathday
	update["birthPlace"] = updateData.BirthPlace
	update["deathPlace"] = updateData.DeathPlace
	update["biography"] = updateData.Biography
	update["avatar"] = updateData.Avatar
	update["address"] = updateData.Address
	update["spouse"] = updateData.Spouse
	update["siblings"] = updateData.Siblings
	update["parents"] = updateData.Parents
	update["children"] = updateData.Children

	// Additional information
	update["nationality"] = updateData.Nationality
	update["ethnicity"] = updateData.Ethnicity
	update["religion"] = updateData.Religion
	update["profession"] = updateData.Profession
	update["education"] = updateData.Education
	update["isPublic"] = updateData.IsPublic
	update["viewers"] = updateData.Viewers
	update["editors"] = updateData.Editors
	update["updatedBy"] = updateData.UId
	update["updatedAt"] = time.Now()
	update["notes"] = updateData.Notes
	update["tags"] = updateData.Tags

	// 8. Update member
	result, err := service.UpdateDocument(
		client, *ctx, "demo", "user",
		bson.M{"uid": updateData.UId},
		bson.M{"$set": update},
	)
	if err != nil {
		utils.ResponseError(c, http.StatusInternalServerError, "Failed to update member")
		return
	}

	if result.ModifiedCount == 0 {
		utils.ResponseError(c, http.StatusBadRequest, "No changes made")
		return
	}

	// 9. Get updated member
	var updatedMember user.UserEntity
	resultUpdated, errUpdate := service.FindOne(client, *ctx, "demo", "user", bson.M{"uid": updateData.UId})
	if errUpdate != nil {
		utils.ResponseError(c, http.StatusInternalServerError, "Failed to get updated member")
	}
	err = resultUpdated.Decode(&updatedMember)
	if err != nil {
		utils.ResponseError(c, http.StatusUnprocessableEntity, "Failed to get parse updated data model to entity")
		return
	}

	// 10. Success response
	utils.ResponseSuccess(c, http.StatusOK, updatedMember)
}

//// GetAllMembers - Lấy danh sách members
//func GetAllMembers(c *gin.Context) {
//	// 1. Get user ID from context
//	userID, exists := c.Get("user_id")
//	if !exists {
//		utils.ResponseError(c, http.StatusUnauthorized, "Unauthorized")
//		return
//	}
//
//	// 2. Get query parameters
//	page := c.DefaultQuery("page", "1")
//	limit := c.DefaultQuery("limit", "10")
//	search := c.Query("search")
//	sortBy := c.DefaultQuery("sort_by", "created_at")
//	sortOrder := c.DefaultQuery("sort_order", "desc")
//
//	// Convert page and limit to integers
//	pageInt, _ := strconv.Atoi(page)
//	limitInt, _ := strconv.Atoi(limit)
//	skip := (pageInt - 1) * limitInt
//
//	// 3. Connect DB
//	client, ctx, cancel, err := config.ConnectDB()
//	if err != nil {
//		utils.ResponseError(c, http.StatusInternalServerError, "Database connection failed")
//		return
//	}
//	defer config.DisconnectDB(client, ctx, cancel)
//
//	// 4. Build filter
//	filter := bson.M{
//		"$or": []bson.M{
//			{"is_public": true},
//			{"id_login": userID},
//			{"viewers": userID},
//		},
//	}
//
//	// Add search condition
//	if search != "" {
//		filter["$and"] = []bson.M{
//			filter,
//			{
//				"$or": []bson.M{
//					{"name": bson.M{"$regex": search, "$options": "i"}},
//					{"email": bson.M{"$regex": search, "$options": "i"}},
//					{"phone": bson.M{"$regex": search, "$options": "i"}},
//				},
//			},
//		}
//	}
//
//	// 5. Set sort order
//	sortOrderInt := 1 // asc
//	if sortOrder == "desc" {
//		sortOrderInt = -1
//	}
//	sort := bson.D{{Key: sortBy, Value: sortOrderInt}}
//
//	// 6. Get total count
//	total, err := service.CountDocuments(client, *ctx, "demo", "user", filter)
//	if err != nil {
//		utils.ResponseError(c, http.StatusInternalServerError, "Database error")
//		return
//	}
//
//	// 7. Find members with pagination
//	var members []user.UserEntity
//	cursor, err := service.Find(
//		client, *ctx, "demo", "user",
//		filter,
//		int64(skip),
//		int64(limitInt),
//		sort,
//	)
//	if err != nil {
//		utils.ResponseError(c, http.StatusInternalServerError, "Database error")
//		return
//	}
//
//	if err = cursor.All(*ctx, &members); err != nil {
//		utils.ResponseError(c, http.StatusInternalServerError, "Database error")
//		return
//	}
//
//	// 8. Calculate pagination info
//	totalPages := (total + int64(limitInt) - 1) / int64(limitInt)
//	hasNext := pageInt < int(totalPages)
//	hasPrev := pageInt > 1
//
//	// 9. Success response
//	utils.ResponseSuccess(c, http.StatusOK, gin.H{
//		"data": members,
//		"pagination": gin.H{
//			"current_page": pageInt,
//			"total_pages":  totalPages,
//			"total_items":  total,
//			"has_next":     hasNext,
//			"has_prev":     hasPrev,
//			"limit":        limitInt,
//		},
//	})
//}
//
//// DeleteMember - Xóa member
//func DeleteMember(c *gin.Context) {
//	// 1. Get user ID from context
//	userID, exists := c.Get("user_id")
//	if !exists {
//		utils.ResponseError(c, http.StatusUnauthorized, "Unauthorized")
//		return
//	}
//
//	// 2. Get member ID from URL
//	memberIDHex := c.Param("id")
//	memberID, err := primitive.ObjectIDFromHex(memberIDHex)
//	if err != nil {
//		utils.ResponseError(c, http.StatusBadRequest, "Invalid member ID")
//		return
//	}
//
//	// 3. Connect DB
//	client, ctx, cancel, err := config.ConnectDB()
//	if err != nil {
//		utils.ResponseError(c, http.StatusInternalServerError, "Database connection failed")
//		return
//	}
//	defer config.DisconnectDB(client, ctx, cancel)
//
//	// 4. Check if member exists and user has permission
//	var member user.UserEntity
//	err = service.FindOne(client, *ctx, "demo", "user", bson.M{"_id": memberID}).Decode(&member)
//	if err != nil {
//		if err == mongo.ErrNoDocuments {
//			utils.ResponseError(c, http.StatusNotFound, "Member not found")
//			return
//		}
//		utils.ResponseError(c, http.StatusInternalServerError, "Database error")
//		return
//	}
//
//	// 5. Check permission (only owner can delete)
//	if member.IdLogin != userID {
//		utils.ResponseError(c, http.StatusForbidden, "You don't have permission to delete this member")
//		return
//	}
//
//	// 6. Delete member
//	result, err := service.DeleteOne(client, *ctx, "demo", "user", bson.M{"_id": memberID})
//	if err != nil {
//		utils.ResponseError(c, http.StatusInternalServerError, "Failed to delete member")
//		return
//	}
//
//	// 7. Success response
//	utils.ResponseSuccess(c, http.StatusOK, gin.H{
//		"message": "Member deleted successfully",
//	})
//}
