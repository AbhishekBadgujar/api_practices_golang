package repository

import (
	"database/sql"
	"time"

	"github.com/AbhishekBadgujar/api_practices_golang/internals/models"
	"github.com/google/uuid"
)

type DatabaseStruct struct {
	DB *sql.DB
}

func NewDatabaseStruct(DBarg *sql.DB) *DatabaseStruct {
	return &DatabaseStruct{DB: DBarg}
}

type RepositoryInterface interface {
	GetAllUsersDB() ([]models.UserData, error)
	GetUserByIdDB(id string) (*models.UserData, error)
	GetUserByEmailDB(email string) (*models.UserData, error)
	UpdateUserByIdDB(id string, reqBody *models.UserData) (*models.UserData, error)
	DeleteUserByIdDB(id string) error
	CreateUserDB(reqBody *models.UserData) (*models.UserData, error)
}

func (dbs *DatabaseStruct) GetAllUsersDB() ([]models.UserData, error) {
	rows, err := dbs.DB.Query(`SELECT id, name, email, age FROM user_data`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []models.UserData
	for rows.Next() {
		var user models.UserData
		if err := rows.Scan(&user.Uid, &user.Name, &user.Email, &user.Age); err != nil {
			return nil, err
		}
		users = append(users, user)
	}
	return users, rows.Err()
}

func (dbs *DatabaseStruct) GetUserByIdDB(id string) (*models.UserData, error) {
	var user models.UserData
	err := dbs.DB.QueryRow(
		`SELECT id, name, email, age FROM user_data WHERE id = ?`, id,
	).Scan(&user.Uid, &user.Name, &user.Email, &user.Age)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (dbs *DatabaseStruct) GetUserByEmailDB(email string) (*models.UserData, error) {
	var user models.UserData
	err := dbs.DB.QueryRow(
		`SELECT id, name, email, age, password_hash FROM user_data WHERE email = ?`, email,
	).Scan(&user.Uid, &user.Name, &user.Email, &user.Age, &user.PasswordHash)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (dbs *DatabaseStruct) UpdateUserByIdDB(id string, reqBody *models.UserData) (*models.UserData, error) {
	res, err := dbs.DB.Exec(
		`UPDATE user_data SET name=?, email=?, age=? WHERE id=?`,
		reqBody.Name, reqBody.Email, reqBody.Age, id,
	)
	if err != nil {
		return nil, err
	}
	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return nil, err
	}
	if rowsAffected == 0 {
		return nil, sql.ErrNoRows
	}
	reqBody.Uid = id
	return reqBody, nil
}

func (dbs *DatabaseStruct) DeleteUserByIdDB(id string) error {
	res, err := dbs.DB.Exec(`DELETE FROM user_data WHERE id=?`, id)
	if err != nil {
		return err
	}
	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (dbs *DatabaseStruct) CreateUserDB(reqBody *models.UserData) (*models.UserData, error) {
	reqBody.Uid = uuid.New().String()[:8]
	_, err := dbs.DB.Exec(
		`INSERT INTO user_data(id, name, email, age, created_at, password_hash) VALUES(?,?,?,?,?,?)`,
		reqBody.Uid, reqBody.Name, reqBody.Email, reqBody.Age, time.Now(), reqBody.PasswordHash,
	)
	if err != nil {
		return nil, err
	}
	return reqBody, nil
}
