package dao

import (
	"database/sql"
	"errors"
	"log"
	"main/base/appconfig"
	"main/base/db"
	"main/entity"
)

type ProductDao interface {
	Create(product entity.Product) (int, error)
	DeleteById(id int) error
	QueryById(id int) (*entity.Product, error)
	List(offset int, limit int) ([]*entity.Product, int, error)
	DeleteWithTx(tx *sql.Tx, id int) error
}

type productDao struct {
	db.DAO
}

func NewProductDao(config *appconfig.Config) ProductDao {
	_db := db.NewMysql()
	err := _db.Init(config.DataBase.MySql.Url, config.DataBase.MySql.MaxIdleConns, config.DataBase.MySql.MaxOpenConns)
	if err != nil {
		log.Fatal(err.Error())
	}
	return &productDao{DAO: _db}
}

func (dao *productDao) Create(product entity.Product) (int, error) {
	
	result, err := dao.DAO.Exec(
		"INSERT INTO products (title, image, category, price, description, stock) VALUES (?, ?, ?, ?, ?, ?)",
		product.Title, product.Image, product.Category, product.Price, product.Description, product.Stock,
	)
	if err != nil {
		log.Panicf("create error: %s", err.Error())
		return -1, err
	}

	id, _ := result.LastInsertId()

	return int(id) , nil
}

func (dao *productDao) DeleteById(id int) error {
	result, err := dao.DAO.Exec(
		"DELETE FROM products WHERE id = ?", id,
	)
	if err != nil {
		log.Panicf("delete error: %s", err.Error())
		return err
	}
	rows,_ := result.RowsAffected()
	if rows == 0 {
		log.Panicf("delete error: %d Not found", id)
	}
	return nil
}

func (dao *productDao) DeleteWithTx(tx *sql.Tx, id int) error {
	result, err := tx.Exec("DELETE FROM product WHERE id = ?", id)
	if err != nil {
		log.Panicf("delete with tx error: %s", err.Error())
		return err
	}
	rows,_ := result.RowsAffected()
	if rows == 0 {
		log.Panicf("delete error: %d Not found", id)
	}
	return nil
}

func (dao *productDao) List(offset int, limit int) ([]*entity.Product, int, error) {
	count, err := dao.DAO.Query("SELECT COUNT(*) FROM products")
	if err != nil {
		log.Panicf("Query error: %s", err.Error())
		return nil, 0, err
	}

	defer count.Close()
	total := 0
	count.Next()
	count.Scan(&total)

	rows, err := dao.DAO.Query(
		"SELECT * FROM products LIMIT ? OFFSET ?",
		limit, offset,
	)
	if err != nil {
		log.Panicf("Query error: %s", err.Error())
		return nil, 0, err
	}
	defer rows.Close()

	var products []*entity.Product
	for rows.Next(){
		var product entity.Product
		err := rows.Scan(&product.Id, &product.Title, &product.Image, &product.Category, &product.Price, &product.Description, &product.Stock)
		if err != nil {
			log.Panicf("Query error: %s", err.Error())
			return nil, 0, err
		}
		products = append(products, &product)
	}
	return products, total, nil
}

func (dao *productDao) QueryById(id int) (*entity.Product, error) {
	rows, err := dao.DAO.Query(
		"SELECT * FROM products WHERE id = ? LIMIT 1", id,
	)
	if err != nil {
		log.Printf("Query error,: %s, %d", err.Error(), id)
		return nil, err
	}
	defer rows.Close()

	exist := rows.Next()
	if !exist {
		log.Printf("Query error: %d not found", id)
		err := errors.New("404 not found")
		return nil, err
	}
	var product entity.Product
	err = rows.Scan(&product.Id, &product.Title, &product.Image, &product.Category, &product.Price, &product.Description, &product.Stock)
	if err != nil {
		log.Printf("Query error: %s", err.Error())
		return nil, err
	}
	return &product, nil
}

