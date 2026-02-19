package validators

import (
	models "ALL_IN_PROJECT/models"
	"fmt"
	"regexp"
	"strings"
)

func CheckValidPhoneOrEmailDetail(phoneOrEmail string) models.ValidationResult {
	if strings.TrimSpace(phoneOrEmail) == "" {
		return models.ValidationResult{
			IsValid: false,
			Message: "Số điện thoại hoặc email không được để trống",
			Field:   "phoneOrEmail",
		}
	}
	if strings.Contains(phoneOrEmail, "@") {
		return CheckValidEmail(phoneOrEmail)
	}
	return CheckValidPhone(phoneOrEmail)

}

func CheckValidUsername(username string) models.ValidationResult {
	if strings.TrimSpace(username) == "" {
		return models.ValidationResult{
			IsValid: false,
			Message: "Tên đăng nhập không được để trống",
			Field:   "username",
		}
	}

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

func CheckValidPhone(phone string) models.ValidationResult {
	// Kiểm tra không được để trống
	if strings.TrimSpace(phone) == "" {
		return models.ValidationResult{
			IsValid: false,
			Message: "Số điện thoại không được để trống",
			Field:   "phone",
		}
	}

	// Regex kiểm tra 10 chữ số (không giới hạn đầu số)
	regexPattern := `^[0-9]{10}$`

	match, _ := regexp.MatchString(regexPattern, phone)

	if !match {
		if len(phone) != 10 {
			return models.ValidationResult{
				IsValid: false,
				Message: "Số điện thoại phải có 10 ký tự",
				Field:   "phone",
			}
		}

		// Nếu đúng 10 ký tự nhưng không match regex -> có ký tự không phải số
		return models.ValidationResult{
			IsValid: false,
			Message: "Số điện thoại chỉ được chứa ký tự số",
			Field:   "phone",
		}
	}

	return models.ValidationResult{
		IsValid: true,
		Message: "Số điện thoại hợp lệ",
	}
}

func CheckValidEmail(email string) models.ValidationResult {

	if strings.TrimSpace(email) == "" {
		return models.ValidationResult{
			IsValid: false,
			Message: "Email không được để trống",
			Field:   "email",
		}
	}
	// Regex kiểm tra email
	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)

	if emailRegex.MatchString(email) {
		return models.ValidationResult{
			IsValid: true,
			Message: "Email hợp lệ",
			Field:   "email",
		}
	}

	return models.ValidationResult{
		IsValid: true,
		Message: "Email hợp lệ",
		Field:   "email",
	}
}

func CheckValidPassword(password string) models.ValidationResult {
	// Kiểm tra độ dài
	fmt.Println("CheckValidPassword: ", password)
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

	// Regex kiểm tra các điều kiện
	hasUpper := regexp.MustCompile(`[A-Z]`).MatchString(password)
	hasLower := regexp.MustCompile(`[a-z]`).MatchString(password)
	hasNumber := regexp.MustCompile(`[0-9]`).MatchString(password)
	hasSpecial := regexp.MustCompile(`[!@#$%^&*()_+\-=\[\]{}|;:,.<>?/\\~` + "`" + `"']`).MatchString(password)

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
			Message: "Mật khẩu phải chứa ít nhất 1 ký tự đặc biệt",
			Field:   "password",
		}
	}

	return models.ValidationResult{
		IsValid: true,
		Message: "Mật khẩu hợp lệ",
	}
}
