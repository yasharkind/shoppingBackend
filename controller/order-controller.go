package controller

import (
	"main/entity"
	"main/service"

	"github.com/gin-gonic/gin"
)

type OrderController interface {
	FindAllByUser(ctx *gin.Context)
	Save(ctx *gin.Context)
}

type orderController struct {
	service service.OrderService
	engine *gin.Engine
}

func (ctrl *orderController) FindAllByUser(ctx*gin.Context) {
	user, exists := ctx.Get("user")
	if !exists && user != nil {
		ctx.JSON(401, gin.H{})
	}
	orders := ctrl.service.FindAllByUser(user.(*entity.User).Id)

	ctx.JSON(200, gin.H{
		"orders": orders,
	})
}

func (ctrl *orderController) Save(ctx *gin.Context) {
	var order entity.Order
	ctx.BindJSON(&order)
	user, exists := ctx.Get("user")
	if !exists || user == nil {
		ctx.AbortWithStatus(401)
		return
	}
	order.UserId = user.(*entity.User).Id
	ctrl.service.Save(order)
	ctx.JSON(201, gin.H{
		"order": order,
	})
}

func NewOrder(service service.OrderService) OrderController {
	return &orderController{service: service}
}
