package repository

import (
	"database/sql"
	"log"
	"tcpserver/config"
	migrations "tcpserver/internal/migration"
	"tcpserver/internal/models"
)

type UserRepository interface {
	CreateUser(user *models.User) error
	DeleteUserByID(user_id int64) error
	DeleteUserByEmail(email string) error

	GetUserByID(user_id int64) (*models.User, error)
	GeUserByEmail(email string) (*models.User, error)
}

func ConnectToSql(cfg *config.RepositoryConfig) *sql.DB {

	dbURL := "postgres://" + cfg.DBUser + ":" + cfg.DBPassword + "@" + cfg.DBHost + ":" + cfg.DBPort + "/" + cfg.DBName + "?sslmode=disable"
	migrations.RunMigrations(cfg.MigrationPath, dbURL)

	dsn := "host=" + cfg.DBHost + " port=" + cfg.DBPort + " user=" + cfg.DBUser + " password=" + cfg.DBPassword + " dbname=" + cfg.DBName + " sslmode=disable"
	db, err := sql.Open(cfg.DBDriver, dsn)
	if err != nil {
		log.Fatal(err)
	}

	connectionerror := db.Ping()

	if connectionerror != nil {
		log.Fatal(err)
	}

	return db
}
