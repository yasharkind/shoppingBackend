package service

import (
	"log"
	"main/base/appconfig"
	"main/dao"
	"main/entity"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type UserService interface {
	Save(entity.User) entity.User
	FindAll() []*entity.User
	FindById(int) (*entity.User, error)
	JWTByEmailAndPassword(string, string) (string, error)
}

type userService struct {
	userdao dao.UserDao
	config  *appconfig.Config
}

func (service *userService) Save(user entity.User) entity.User {
	hash, err := bcrypt.GenerateFromPassword([]byte(user.Password), 10)
	if err != nil {
		log.Printf("hashing error: %s", err)
	}
	user.Password = string(hash)
	id, err := service.userdao.Create(user)
	if err != nil {
		log.Panic(err.Error())
	}
	user.Id = id
	return user
}

func (service *userService) FindAll() []*entity.User {
	users,_,_ := service.userdao.List(0,1000)
	return users
}

func (service *userService) FindById(id int) (*entity.User, error) {
	user, err := service.userdao.QueryById(id)
	if err != nil {
		log.Printf("FindById error %s", err.Error())
		return nil, err
	}
	return user, nil
}

func (service *userService) FindByToken(token string) (*entity.User, error) {
	user, err := service.userdao.QueryByToken(token)
	if err != nil {
		log.Printf("findbytoken error: %s", err)
		return nil, err
	}
	return user, nil
}

func (service *userService) JWTByEmailAndPassword(email string, password string) (string, error) {
	user, err := service.userdao.QueryByEmailAndPassword(email, password)
	if err != nil {
		log.Printf("jwtbyemailandpassword error: %s", err)
		return "", err
	}
	if user == nil {
		log.Printf("user by email %s not found", email)
		return "", nil
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub": user.Id,
		"exp": time.Now().Add(time.Hour * 24 * 30).Unix(),
	})

	tokenString, err := token.SignedString([]byte(service.config.Secret))
	if err != nil {
		log.Printf("failed to create token %s", err)
		return "", err
	}
	return tokenString, nil
}

func NewUser(config *appconfig.Config) UserService {
	return &userService{userdao : dao.NewUserDao(config), config : config}
}
