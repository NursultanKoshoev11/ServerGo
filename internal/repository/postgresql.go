package repository

import (
	"database/sql"
	"log"
	"tcpserver/internal/models"
)

type PostgresUserRepository struct {
	db *sql.DB
}

func NewPostgresUserRepository(db *sql.DB) UserRepository {
	return &PostgresUserRepository{db: db}
}

func (r *PostgresUserRepository) DeleteUserByID(user_id int64) error {
	_, err := r.db.Exec("DELETE FROM users WHERE id = $1", user_id)
	log.Println(err)
	return err
}
func (r *PostgresUserRepository) DeleteUserByEmail(email string) error {
	_, err := r.db.Exec("DELETE FROM users WHERE email = $1", email)
	log.Println(err)
	return err
}

func (r *PostgresUserRepository) CreateUser(user *models.User) error {
	err := r.db.QueryRow("INSERT INTO users (email, password) VALUES ($1, $2, $3) RETURNING id", user.Email, user.Password).Scan(&user.ID)
	log.Println(err)
	return err
}

func (r *PostgresUserRepository) GetUserByID(user_id int64) (*models.User, error) {
	var user models.User
	row := r.db.QueryRow("SELECT id, email, password FROM users WHERE id=$1", user_id)
	err := row.Scan(&user.ID, &user.Email, &user.Password)
	if err != nil {
		log.Println(err)
		return nil, err
	}
	return &user, nil
}

func (r *PostgresUserRepository) GeUserByEmail(email string) (*models.User, error) {
	var user models.User
	row := r.db.QueryRow("SELECT id, email, password, FROM users WHERE email=$1", email)
	err := row.Scan(&user.ID, &user.Email, &user.Password)
	if err != nil {
		log.Println(err)
		return nil, err
	}
	return &user, nil
}
