package auth

import (
	"log"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

var DB *gorm.DB

func Users() *gorm.DB {
	return DB.Table("users")
}
func SetDB(db *gorm.DB) {
	DB = db
}

func Register(user User) RegisterResponse {
	result := Users().Where("username = ?", user.UserName).First(&user)
	// if not existed, result will not be nil , create a new user
	if result.Error != nil {
		DB.Create(&user)
		return RegisterResponse{Error: ""}
	}
	return RegisterResponse{Error: "This userName is existed. Please choose other names."}
}

func Login(userName, password string) LoginResponse {

	var user User
	result := Users().Where("username = ?", userName).First(&user)
	if result.Error != nil {
		return LoginResponse{Error: "This userName is not existed. Please choose other names."}
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.HashKey), []byte(password)); err == nil {
		return LoginResponse{Error: "",
			UserId:   user.ID,
			UserName: user.UserName,
		}
	}

	return LoginResponse{Error: "Password is wrong."}
}

func LoginWithToken(token string) LoginResponse {
	var user User
	claims, err := ParseAndValidateToken(token)
	if err != nil {
		log.Println("err:", err)
		return LoginResponse{Error: "Token is invalid."}
	}
	// log.Println(claims)
	Users().Where("id = ?", claims.UserId).First(&user)

	if DB.Error != nil {
		return LoginResponse{Error: "This userName is not existed. Please choose other names."}
	}
	// if auth.ParseAndValidateToken(token)
	return LoginResponse{Error: "",
		UserId:   user.ID,
		UserName: user.UserName,
	}
}
