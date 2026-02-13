package models

type ValidationResult struct {
	IsValid bool
	Message string
	Field   string // "email", "username", "password"
}
