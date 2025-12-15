package dao

import (
	"database/sql"
	"log"
	"main/base/appconfig"
	"main/base/db"
	"main/entity"
)

type OrderDao interface {
	Create(entity.Order) (int, error)
	DeleteById(int) error
	QueryById(int) (*entity.Order, error)
	ListByUser(id int, offset int, limit int) ([]*entity.Order, int, error)
	DeleteWithTx(tx *sql.Tx, id int) error
}

type orderDao struct {
	db.DAO
}

func NewOrderDao(config *appconfig.Config) OrderDao {
	_db := db.NewMysql()
	err := _db.Init(config.DataBase.MySql.Url, config.DataBase.MySql.MaxIdleConns, config.DataBase.MySql.MaxOpenConns)
	if err != nil {
		log.Fatal(err.Error())
	}
	return &orderDao{DAO: _db}
}

func (dao *orderDao) Create(order entity.Order) (int, error) {
	
	result, err := dao.DAO.Exec(
		"INSERT INTO orders (user_id, product_id, first_name, last_name, address, city, postal_code, phone_number) VALUES (?, ?, ?, ?, ?, ?, ?, ?)",
		order.UserId, order.ProductId,
		order.FirstName, order.LastName,
		order.Address, order.City, order.PostalCode, order.PhoneNumber,
	)
	if err != nil {
		log.Panicf("create error: %s", err.Error())
		return -1, err
	}

	id, _ := result.LastInsertId()

	return int(id) , nil
}

func (dao *orderDao) DeleteById(id int) error {
	result, err := dao.DAO.Exec(
		"DELETE FROM orders WHERE id = ?", id,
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

func (dao *orderDao) DeleteWithTx(tx *sql.Tx, id int) error {
	result, err := tx.Exec("DELETE FROM order WHERE id = ?", id)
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

func (dao *orderDao) ListByUser(id int ,offset int, limit int) ([]*entity.Order, int, error) {
	count, err := dao.DAO.Query("SELECT COUNT(*) FROM orders")
	if err != nil {
		log.Panicf("Query error: %s", err.Error())
		return nil, 0, err
	}

	defer count.Close()
	total := 0
	count.Next()
	count.Scan(&total)

	rows, err := dao.DAO.Query(
		"SELECT * FROM orders WHERE user_id = ? LIMIT ? OFFSET ?",
		id,limit, offset,
	)
	if err != nil {
		log.Panicf("Query error: %s", err.Error())
		return nil, 0, err
	}
	defer rows.Close()

	var orders []*entity.Order
	for rows.Next(){
		var order entity.Order
		err := rows.Scan(&order.Id, &order.UserId, &order.ProductId,
						 &order.FirstName, &order.LastName,
						 &order.Address, &order.City, &order.PostalCode, &order.PhoneNumber)
		if err != nil {
			log.Panicf("Query error: %s", err.Error())
			return nil, 0, err
		}
		orders = append(orders, &order)
	}
	return orders, total, nil
}

func (dao *orderDao) QueryById(id int) (*entity.Order, error) {
	rows, err := dao.DAO.Query(
		"SELECT * FROM orders o WHERE id = ? LIMIT = 1", id,
	)
	if err != nil {
		log.Panicf("Query error: %s", err.Error())
		return nil, err
	}
	defer rows.Close()

	exist := rows.Next()
	if !exist {
		log.Panicf("Query error: %d not found", id)
		return nil, nil
	}
	var order entity.Order
	err = rows.Scan(&order.Id, &order.UserId, &order.ProductId,
					&order.FirstName, &order.LastName,
					&order.Address, &order.City, &order.PostalCode, &order.PhoneNumber)

	if err != nil {
		log.Panicf("Query error: %s", err.Error())
		return nil, err
	}
	return &order, nil
}

