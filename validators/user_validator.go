package validators

import (
	models "ALL_IN_PROJECT/models"
	"fmt"
	"regexp"
	"strings"
	"unicode"
)

func ValidateEmailAndUsernameAndPasswordDetail(email string, username string, password string) models.ValidationResult {
	fmt.Println("ValidateEmailOrUsernameAndPasswordDetail: email, username, password: ", email, password)
	// Kiểm tra trống
	if strings.TrimSpace(username) == "" {
		return models.ValidationResult{
			IsValid: false,
			Message: "Username không được để trống",
			Field:   "emailOrUsername",
		}
	}
	if strings.TrimSpace(email) == "" {
		return models.ValidationResult{
			IsValid: false,
			Message: "Username không được để trống",
			Field:   "emailOrUsername",
		}
	}

	if strings.TrimSpace(password) == "" {
		return models.ValidationResult{
			IsValid: false,
			Message: "Mật khẩu không được để trống",
			Field:   "password",
		}
	}

	// Kiểm tra email
	if !isValidEmail(email) {
		return models.ValidationResult{
			IsValid: false,
			Message: "Email không hợp lệ. Vui lòng nhập đúng định dạng email",
			Field:   "email",
		}
	}

	// Validate username
	if result := isValidUsernameDetail(username); !result.IsValid {
		return result
	}

	// Kiểm tra password
	if result := isValidPasswordDetail(password); !result.IsValid {
		return result
	}

	return models.ValidationResult{
		IsValid: true,
		Message: "Thông tin đăng nhập hợp lệ",
	}
}
func ValidateUsernameOrEmailAndPasswordDetail(emailOrUsername string, password string) models.ValidationResult {
	fmt.Println("ValidateUsernameOrEmailAndPasswordDetail: ", emailOrUsername, password)
	// Kiểm tra trống
	if strings.TrimSpace(emailOrUsername) == "" {
		return models.ValidationResult{
			IsValid: false,
			Message: "Email hoặc username không được để trống",
			Field:   "emailOrUsername",
		}
	}

	if strings.TrimSpace(password) == "" {
		return models.ValidationResult{
			IsValid: false,
			Message: "Mật khẩu không được để trống",
			Field:   "password",
		}
	}

	// Kiểm tra email hoặc username
	if strings.Contains(emailOrUsername, "@") {
		// Validate email
		if !isValidEmail(emailOrUsername) {
			return models.ValidationResult{
				IsValid: false,
				Message: "Email không hợp lệ. Vui lòng nhập đúng định dạng email",
				Field:   "email",
			}
		}
	} else {
		// Validate username
		if result := isValidUsernameDetail(emailOrUsername); !result.IsValid {
			return result
		}
	}

	// Kiểm tra password
	if result := isValidPasswordDetail(password); !result.IsValid {
		return result
	}

	return models.ValidationResult{
		IsValid: true,
		Message: "Thông tin đăng nhập hợp lệ",
	}
}

func isValidUsernameDetail(username string) models.ValidationResult {
	// Kiểm tra độ dài
	if len(username) < 6 {
		return models.ValidationResult{
			IsValid: false,
			Message: "Username phải có ít nhất 6 ký tự",
			Field:   "username",
		}
	}

	if len(username) > 40 {
		return models.ValidationResult{
			IsValid: false,
			Message: "Username không được vượt quá 40 ký tự",
			Field:   "username",
		}
	}

	// Kiểm tra ký tự đầu tiên
	firstChar := username[0]
	if !((firstChar >= 'a' && firstChar <= 'z') || (firstChar >= 'A' && firstChar <= 'Z')) {
		return models.ValidationResult{
			IsValid: false,
			Message: "Username phải bắt đầu bằng chữ cái",
			Field:   "username",
		}
	}

	// Kiểm tra ký tự hợp lệ
	usernameRegex := regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9_.]*$`)
	if !usernameRegex.MatchString(username) {
		return models.ValidationResult{
			IsValid: false,
			Message: "Username chỉ được chứa chữ cái, số, dấu gạch dưới (_) và dấu chấm (.)",
			Field:   "username",
		}
	}

	return models.ValidationResult{
		IsValid: true,
		Message: "Username hợp lệ",
	}
}

// Kiểm tra email hợp lệ
func isValidEmail(email string) bool {
	// Regex kiểm tra email
	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)

	// Kiểm tra độ dài
	if len(email) < 5 || len(email) > 254 {
		return false
	}

	// Kiểm tra format
	return emailRegex.MatchString(email)
}

func isValidPasswordDetail(password string) models.ValidationResult {
	// Kiểm tra độ dài
	if len(password) < 8 {
		return models.ValidationResult{
			IsValid: false,
			Message: "Mật khẩu phải có ít nhất 8 ký tự",
			Field:   "password",
		}
	}

	// Kiểm tra khoảng trắng
	if strings.Contains(password, " ") {
		return models.ValidationResult{
			IsValid: false,
			Message: "Mật khẩu không được chứa khoảng trắng",
			Field:   "password",
		}
	}

	var (
		hasUpper   = false
		hasLower   = false
		hasNumber  = false
		hasSpecial = false
	)

	specialChars := "!@#$%^&*()_+-=[]{}|;:,.<>?"

	for _, char := range password {
		switch {
		case unicode.IsUpper(char):
			hasUpper = true
		case unicode.IsLower(char):
			hasLower = true
		case unicode.IsNumber(char):
			hasNumber = true
		case strings.ContainsRune(specialChars, char):
			hasSpecial = true
		}
	}

	if !hasUpper {
		return models.ValidationResult{
			IsValid: false,
			Message: "Mật khẩu phải chứa ít nhất 1 chữ hoa",
			Field:   "password",
		}
	}

	if !hasLower {
		return models.ValidationResult{
			IsValid: false,
			Message: "Mật khẩu phải chứa ít nhất 1 chữ thường",
			Field:   "password",
		}
	}

	if !hasNumber {
		return models.ValidationResult{
			IsValid: false,
			Message: "Mật khẩu phải chứa ít nhất 1 số",
			Field:   "password",
		}
	}

	if !hasSpecial {
		return models.ValidationResult{
			IsValid: false,
			Message: "Mật khẩu phải chứa ít nhất 1 ký tự đặc biệt (!@#$%^&*()_+-=[]{}|;:,.<>?)",
			Field:   "password",
		}
	}

	return models.ValidationResult{
		IsValid: true,
		Message: "Mật khẩu hợp lệ",
	}
}
