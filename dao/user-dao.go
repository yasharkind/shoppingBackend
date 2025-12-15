package dao

import (
	"database/sql"
	"log"
	"main/base/appconfig"
	"main/base/db"
	"main/entity"

	"golang.org/x/crypto/bcrypt"
)
type UserDao interface {
	Create(user entity.User) (int, error)
	DeleteById(id int) error
	QueryById(id int) (*entity.User, error)
	List(offset int, limit int) ([]*entity.User, int, error)
	DeleteWithTx(tx *sql.Tx, id int) error
	QueryByToken(token string) (*entity.User, error)
	QueryByEmailAndPassword(string, string) (*entity.User, error)
}

type userDao struct {
	db.DAO
}

func NewUserDao(config *appconfig.Config) UserDao {
	_db := db.NewMysql()
	err := _db.Init(config.DataBase.MySql.Url, config.DataBase.MySql.MaxIdleConns, config.DataBase.MySql.MaxOpenConns)
	if err != nil {
		log.Fatal(err.Error())
	}
	return &userDao{DAO: _db}
}

func (dao *userDao) Create(user entity.User) (int, error) {
	result, err := dao.DAO.Exec(
		"INSERT INTO users (name, password, email, lastname) VALUES (?, ?, ?, ?)",
		user.Name, user.Password, user.Email, user.Lastname,
	)
	if err != nil {
		log.Printf("create error: %s", err.Error())
		return -1, err
	}

	id, _ := result.LastInsertId()

	return int(id) , nil
}

func (dao *userDao) DeleteById(id int) error {
	result, err := dao.DAO.Exec(
		"DELETE FROM users WHERE id = ?", id,
	)
	if err != nil {
		log.Printf("delete error: %s", err.Error())
		return err
	}
	rows,_ := result.RowsAffected()
	if rows == 0 {
		log.Printf("delete error: %d Not found", id)
	}
	return nil
}

func (dao *userDao) DeleteWithTx(tx *sql.Tx, id int) error {
	result, err := tx.Exec("DELETE FROM users WHERE id = ?", id)
	if err != nil {
		log.Printf("delete with tx error: %s", err.Error())
		return err
	}
	rows,_ := result.RowsAffected()
	if rows == 0 {
		log.Printf("delete error: %d Not found", id)
	}
	return nil
}

func (dao *userDao) List(offset int, limit int) ([]*entity.User, int, error) {
	count, err := dao.DAO.Query("SELECT COUNT(*) FROM users")
	if err != nil {
		log.Printf("Query error: %s", err.Error())
		return nil, 0, err
	}

	defer count.Close()
	total := 0
	count.Next()
	count.Scan(&total)

	rows, err := dao.DAO.Query(
		"SELECT * FROM users LIMIT ? OFFSET ?",
		limit, offset,
	)
	if err != nil {
		log.Printf("Query error: %s", err.Error())
		return nil, 0, err
	}
	defer rows.Close()

	var users []*entity.User
	for rows.Next(){
		var user entity.User
		err := rows.Scan(&user.Id, &user.Name, &user.Password, &user.Email, &user.Lastname)
		if err != nil {
			log.Printf("Query error: %s", err.Error())
			return nil, 0, err
		}
		users = append(users, &user)
	}
	return users, total, nil
}

func (dao *userDao) QueryById(id int) (*entity.User, error) {
	rows, err := dao.DAO.Query(
		"SELECT * FROM users WHERE id = ? LIMIT 1", id,
	)
	if err != nil {
		log.Printf("Query error: %s", err.Error())
		return nil, err
	}
	defer rows.Close()

	exist := rows.Next()
	if !exist {
		log.Printf("Query error: %d not found", id)
		return nil, nil
	}
	var user entity.User
	err = rows.Scan(&user.Id, &user.Name, &user.Password, &user.Email, &user.Lastname)
	if err != nil {
		log.Printf("Query error: %s", err.Error())
		return nil, err
	}
	return &user, nil
}

func (dao *userDao) QueryByToken(token string) (*entity.User, error) {
	rows, err := dao.DAO.Query(
		"SELECT * FROM users WHERE password = ? LIMIT 1", token,
	)	
	if err != nil {
		log.Printf("Query error: %s",err)
		return nil, err
	}
	defer rows.Close()

	exists := rows.Next()
	if !exists {
		log.Printf("Query error: %s not found", token)
		return nil , nil
	}

	var user entity.User	
	err = rows.Scan(&user.Id, &user.Name, &user.Password, &user.Email, &user.Lastname)
	if err != nil {
		log.Printf("Query error: %s", err)
		return nil, err
	}
	return &user, nil
}

func (dao *userDao) QueryByEmailAndPassword(email string, password string) (*entity.User, error) {
	
	rows, err := dao.DAO.Query(
		"SELECT * FROM users WHERE email = ? LIMIT 1", email,
	)	
	if err != nil {
		log.Printf("Query error: %s",err)
		return nil, err
	}
	defer rows.Close()

	exists := rows.Next()
	if !exists {
		log.Printf("Query error: %s not found", email)
		return nil , nil
	}

	var user entity.User	
	err = rows.Scan(&user.Id, &user.Name, &user.Password, &user.Email, &user.Lastname)
	if err != nil {
		log.Printf("Query error: %s", err)
		return nil, err
	}
	log.Printf("%s\n%s", password, user.Password)
	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
	if err != nil {
		log.Printf("Query error %s", err)
		return nil, err
	}
	return &user, nil
}
