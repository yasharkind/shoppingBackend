package router

import (
	"main/controller"
	"github.com/gin-gonic/gin"
)

func RegisterUser(e *gin.Engine, ctrl controller.UserController) {
	group := e.Group("/users")
	group.POST("/login", ctrl.Login)
	group.POST("/register", ctrl.Save) // register
}

func RegisterProduct(e *gin.Engine, ctrl controller.ProductController) {
	group := e.Group("/products")
	group.GET("", ctrl.FindAll)
	group.GET("/:id", ctrl.FindById)
	group.POST("/new", ctrl.Save)
}

func RegisterOrder(e *gin.Engine, ctrl controller.OrderController) {
	group := e.Group("/orders")
	group.GET("", ctrl.FindAllByUser)
	group.POST("", ctrl.Save)
}
