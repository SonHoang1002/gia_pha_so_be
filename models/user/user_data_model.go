package user

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type UserCreateModel struct {
	UId            string `bson:"uid" json:"uid"`
	Username       string `bson:"username" json:"username"`
	HashedPassword string `bson:"hashed_password" json:"hashed_password"`
	Password       string `bson:"password" json:"password"`
	Email          string `bson:"email" json:"email"`
	Role           string `bson:"role" json:"role"` // default is Member
	RealName       string `bson:"realName" json:"realName"`
	Gender         string `bson:"gender" json:"gender"`     // male, female, other
	Birthday       string `bson:"birthday" json:"birthday"` // YYYY-MM-DD
	Deathday       string `bson:"deathday" json:"deathday"`
	BirthPlace     string `bson:"birthPlace" json:"birthPlace"`
	DeathPlace     string `bson:"deathPlace" json:"deathPlace"`
	Biography      string `bson:"biography" json:"biography"`
	Avatar         string `bson:"avatar" json:"avatar"` // URL to image

	// Contact information
	Phone   string `bson:"phone" json:"phone"`
	Address string `bson:"address" json:"address"`

	// Family relationships
	//Generation int                  `bson:"generation" json:"generation"`                 // Thế hệ thứ mấy
	Spouse   []string `bson:"spouse" json:"spouse"`     // Vợ/chồng
	Siblings []string `bson:"siblings" json:"siblings"` // Anh chị em ruột
	Parents  []string `bson:"parents" json:"parents"`   // Cha mẹ
	Children []string `bson:"children" json:"children"` // Con cái

	// Additional information
	Nationality string `bson:"nationality" json:"nationality"`
	Ethnicity   string `bson:"ethnicity" json:"ethnicity"`
	Religion    string `bson:"religion" json:"religion"`
	Profession  string `bson:"profession" json:"profession"`
	Education   string `bson:"education" json:"education"`

	// Privacy and sharing
	IsPublic bool     `bson:"isPublic" json:"isPublic"` // Có công khai không
	Viewers  []string `bson:"viewers" json:"viewers"`   // Ai được xem
	Editors  []string `bson:"editors" json:"editors"`   // Ai được sửa

	// Metadata
	CreatedBy string     `bson:"createdBy" json:"createdBy"`
	UpdatedBy string     `bson:"updatedBy" json:"updatedBy"`
	CreatedAt time.Time  `bson:"createdAt" json:"createdAt"`
	UpdatedAt time.Time  `bson:"updatedAt" json:"updatedAt"`
	DeletedAt *time.Time `bson:"deletedAt" json:"deletedAt"` // Soft delete

	// Notes
	Notes string   `bson:"notes" json:"notes"`
	Tags  []string `bson:"tags" json:"tags"`
}

type UserInitDataModel struct {
	UId        string   `bson:"uid" json:"uid"`
	Role       string   `bson:"role" json:"role"` // default is Member
	RealName   string   `bson:"realName" json:"realName"`
	Gender     string   `bson:"gender" json:"gender"`     // male, female, other
	Birthday   string   `bson:"birthday" json:"birthday"` // YYYY-MM-DD
	Deathday   string   `bson:"deathday" json:"deathday"`
	BirthPlace string   `bson:"birthPlace" json:"birthPlace"`
	DeathPlace string   `bson:"deathPlace" json:"deathPlace"`
	Biography  string   `bson:"biography" json:"biography"`
	Avatar     string   `bson:"avatar" json:"avatar"`     // URL to image
	Address    string   `bson:"address" json:"address"`   // Thế hệ thứ mấy
	Spouse     []string `bson:"spouse" json:"spouse"`     // Vợ/chồng
	Siblings   []string `bson:"siblings" json:"siblings"` // Anh chị em ruột
	Parents    []string `bson:"parents" json:"parents"`   // Cha mẹ
	Children   []string `bson:"children" json:"children"` // Con cái

	// Additional information
	Nationality string `bson:"nationality" json:"nationality"`
	Ethnicity   string `bson:"ethnicity" json:"ethnicity"`
	Religion    string `bson:"religion" json:"religion"`
	Profession  string `bson:"profession" json:"profession"`
	Education   string `bson:"education" json:"education"`

	// Privacy and sharing
	IsPublic bool                 `bson:"isPublic" json:"isPublic"` // Có công khai không
	Viewers  []primitive.ObjectID `bson:"viewers" json:"viewers"`   // Ai được xem
	Editors  []primitive.ObjectID `bson:"editors" json:"editors"`   // Ai được sửa

	// Metadata
	CreatedBy string     `bson:"createdBy" json:"createdBy"`
	UpdatedBy string     `bson:"updatedBy" json:"updatedBy"`
	CreatedAt time.Time  `bson:"createdAt" json:"createdAt"`
	UpdatedAt time.Time  `bson:"updatedAt" json:"updatedAt"`
	DeletedAt *time.Time `bson:"deletedAt" json:"deletedAt"` // Soft delete

	// Notes
	Notes string   `bson:"notes" json:"notes"`
	Tags  []string `bson:"tags" json:"tags"`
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

func (m *UserCreateModel) IsAdmin() bool {
	return m.Role == RoleAdmin
}

func (m *UserCreateModel) IsEditor() bool {
	return m.Role == RoleEditor || m.Role == RoleAdmin
}

func (m *UserCreateModel) CanView(uid string) bool {
	if m.IsPublic {
		return true
	}

	for _, viewer := range m.Viewers {
		if viewer == uid {
			return true
		}
	}

	return false
}

func (m *UserCreateModel) CanEdit(uid string) bool {
	for _, editor := range m.Editors {
		if editor == uid {
			return true
		}
	}

	return uid == m.CreatedBy || uid == m.UpdatedBy
}
