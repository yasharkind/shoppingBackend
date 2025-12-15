package service

import (
	"log"
	"main/base/appconfig"
	"main/dao"
	"main/entity"
)

type ProductService interface {
	Save(entity.Product) entity.Product
	FindAll() []*entity.Product
	FindById(int) (*entity.Product, error)
}

type productService struct {
	productdao dao.ProductDao
}

func (service *productService) Save(product entity.Product) entity.Product {
	id, err := service.productdao.Create(product)
	if err != nil {
		log.Panic(err.Error())
	}
	product.Id = id
	return product
}

func (service *productService) FindAll() []*entity.Product {
	products,_,_ := service.productdao.List(0,1000)
	return products
}

func (service *productService) FindById(id int) (*entity.Product, error) {
	product, err := service.productdao.QueryById(id)
	if err != nil {
		log.Print("service")
		return nil, err
	}
	return product, nil
}

func NewProduct(config *appconfig.Config) ProductService {
	return &productService{productdao : dao.NewProductDao(config)}
}


