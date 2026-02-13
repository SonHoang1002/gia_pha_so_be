package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Member struct {
	// Core fields
	ID      primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	IdLogin primitive.ObjectID `bson:"idLogin,omitempty" json:"idLogin"`

	// Personal information
	Role     string `bson:"role" json:"role"`
	RealName string `bson:"realName" json:"realName"`
	//Nickname   string `bson:"nickname,omitempty" json:"nickname,omitempty"`
	Gender     string `bson:"gender" json:"gender"`     // male, female, other
	Birthday   string `bson:"birthday" json:"birthday"` // YYYY-MM-DD
	Deathday   string `bson:"deathday,omitempty" json:"deathday,omitempty"`
	BirthPlace string `bson:"birthPlace,omitempty" json:"birthPlace,omitempty"`
	DeathPlace string `bson:"deathPlace,omitempty" json:"deathPlace,omitempty"`
	Biography  string `bson:"biography,omitempty" json:"biography,omitempty"`
	Avatar     string `bson:"avatar,omitempty" json:"avatar,omitempty"` // URL to image

	// Contact information
	Phone   string `bson:"phone,omitempty" json:"phone,omitempty"`
	Address string `bson:"address,omitempty" json:"address,omitempty"`

	// Family relationships
	//Generation int                  `bson:"generation" json:"generation"`                 // Thế hệ thứ mấy
	Spouse   []primitive.ObjectID `bson:"spouse,omitempty" json:"spouse,omitempty"`     // Vợ/chồng
	Siblings []primitive.ObjectID `bson:"siblings,omitempty" json:"siblings,omitempty"` // Anh chị em ruột
	Parents  []primitive.ObjectID `bson:"parents,omitempty" json:"parents,omitempty"`   // Cha mẹ
	Children []primitive.ObjectID `bson:"children,omitempty" json:"children,omitempty"` // Con cái

	// Additional information
	Nationality string `bson:"nationality,omitempty" json:"nationality,omitempty"`
	Ethnicity   string `bson:"ethnicity,omitempty" json:"ethnicity,omitempty"`
	Religion    string `bson:"religion,omitempty" json:"religion,omitempty"`
	Profession  string `bson:"profession,omitempty" json:"profession,omitempty"`
	Education   string `bson:"education,omitempty" json:"education,omitempty"`

	// Privacy and sharing
	IsPublic bool                 `bson:"isPublic" json:"isPublic"`                   // Có công khai không
	Viewers  []primitive.ObjectID `bson:"viewers,omitempty" json:"viewers,omitempty"` // Ai được xem
	Editors  []primitive.ObjectID `bson:"editors,omitempty" json:"editors,omitempty"` // Ai được sửa

	// Metadata
	CreatedBy primitive.ObjectID `bson:"createdBy,omitempty" json:"createdBy,omitempty"`
	UpdatedBy primitive.ObjectID `bson:"updatedBy,omitempty" json:"updatedBy,omitempty"`
	CreatedAt time.Time          `bson:"createdAt" json:"createdAt"`
	UpdatedAt time.Time          `bson:"updatedAt" json:"updatedAt"`
	DeletedAt *time.Time         `bson:"deletedAt,omitempty" json:"deletedAt,omitempty"` // Soft delete

	// Notes
	//Notes string   `bson:"notes,omitempty" json:"notes,omitempty"`
	//Tags  []string `bson:"tags,omitempty" json:"tags,omitempty"`
}

// Constants for roles
const (
	RoleAdmin  = "admin"
	RoleEditor = "editor"
	RoleViewer = "viewer"
	RoleMember = "member"
)

// Constants for gender
const (
	GenderMale   = "male"
	GenderFemale = "female"
	GenderOther  = "other"
)

// Constants for status
const (
	StatusActive   = "active"
	StatusInactive = "inactive"
	StatusPending  = "pending"
	StatusDeleted  = "deleted"
)

// Methods for Member
func (m *Member) IsAdmin() bool {
	return m.Role == RoleAdmin
}

func (m *Member) IsEditor() bool {
	return m.Role == RoleEditor || m.Role == RoleAdmin
}

func (m *Member) CanView(userId primitive.ObjectID) bool {
	if m.IsPublic {
		return true
	}

	for _, viewer := range m.Viewers {
		if viewer == userId {
			return true
		}
	}

	return false
}

func (m *Member) CanEdit(userId primitive.ObjectID) bool {
	for _, editor := range m.Editors {
		if editor == userId {
			return true
		}
	}

	return userId == m.CreatedBy || userId == m.UpdatedBy
}
