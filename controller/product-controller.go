package controller

import (
	"log"
	"main/entity"
	"main/service"
	"strconv"

	"github.com/gin-gonic/gin"
)

type ProductController interface {
	FindAll(ctx *gin.Context) 	
	Save(ctx *gin.Context)
	FindById(ctx *gin.Context)
}

type productController struct {
	service service.ProductService
	engine *gin.Engine
}

func (ctrl *productController) FindAll(ctx *gin.Context) {
	products := ctrl.service.FindAll()

	ctx.JSON(200, gin.H{
		"products": products,
	})
}

func (ctrl *productController) Save(ctx *gin.Context) {
	var product entity.Product
	ctx.BindJSON(&product)
	ctrl.service.Save(product)
	ctx.JSON(200, gin.H{
		"product": product,
	})
}

func (ctrl *productController) FindById(ctx *gin.Context) {
	id, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		ctx.JSON(405, gin.H{
			"err" : err.Error(),
		})
		return
	}
	product, err := ctrl.service.FindById(id)
	if err != nil {
		log.Print("router")
		ctx.JSON(404, gin.H{
			"err" : err.Error(),
		})
		return
	}
	ctx.JSON(200, gin.H {
		"product": product,
	})
}

func NewProduct(service service.ProductService) ProductController {
	return &productController{service: service}
}
