package models

type UserRegisterDataModel struct {
	Username string `json:"username"`
	Phone    string `json:"phone"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type UserLoginDataModel struct {
	PhoneOrEmail string `json:"phoneOrEmail"`
	Password     string `json:"password"`
}
