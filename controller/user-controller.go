package controller

import (
	"log"
	"main/entity"
	"main/service"
	"strconv"

	"github.com/gin-gonic/gin"
)

type UserController interface {
	FindAll(ctx *gin.Context)
	Save(ctx *gin.Context) 
	FindById(ctx *gin.Context)
	Login(ctx *gin.Context)
}

type controller struct {
	service service.UserService
	engine *gin.Engine
}

func (ctrl *controller) FindAll(ctx *gin.Context) {
	users := ctrl.service.FindAll()
		ctx.JSON(200, gin.H{
			"users": users,
		})
}

func (ctrl *controller) Save(ctx *gin.Context){
	var user entity.User
		err := ctx.BindJSON(&user)
		if err != nil {
			log.Panic(err.Error())
		}
		user = ctrl.service.Save(user)
		ctx.JSON(201, gin.H {
			"user": user,
		})
}

func (ctrl *controller) FindById(ctx *gin.Context ){
	id, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		ctx.JSON(401, gin.H{
			"err": err.Error(),
		})
		return
	}
	ctrl.service.FindById(id)
}

func (ctrl *controller) Login(ctx *gin.Context) {
	var req struct{
		Email    string
		Password string
	}
	err := ctx.Bind(&req)
	if err != nil {
		log.Printf("bind error %s", err)
		ctx.AbortWithStatus(401)
		return
	}
	token,err := ctrl.service.JWTByEmailAndPassword(req.Email, req.Password)
	if err != nil {
		log.Print(err)
		ctx.AbortWithStatus(401)
		return
	}
	if token == "" {
		ctx.AbortWithStatus(404)
		return
	}
	ctx.JSON(200, gin.H{"token" : token})
}

func NewUser(service service.UserService) UserController {
	var ctrl controller
	ctrl.service = service
	
	return &ctrl
}
