package repo

import (
	"context"
	"data-storage-user-service/internal/entity"
	"errors"
	"fmt"
	"log"
	"os"
	"reflect"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/spf13/viper"
	"golang.org/x/crypto/bcrypt"
)

type UserRepository struct {
	db *pgx.Conn
}

func NewUserRepository(ctx context.Context) *UserRepository {
	logger := log.New(os.Stdout, " [UserRepository.go] ", log.LstdFlags|log.Lshortfile)
	conn, err := pgx.Connect(ctx, fmt.Sprintf("postgresql://%s:%s@%s/%s?sslmode=disable", viper.GetString("POSTGRES_USER"), viper.GetString("POSTGRES_PASSWORD"), "localhost", viper.GetString("POSTGRES_DB")))
	if err != nil {
		logger.Fatal(err)
	}
	if conn.Ping(ctx) != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			logger.Fatal(pgErr.Code, pgErr.Message)
		}
	}

	return &UserRepository{
		db: conn,
	}
}

func (u UserRepository) GetUserById(ctx context.Context, id int) (entity.UserEntity, error) {
	logger := log.New(os.Stdout, " [UserRepository.go] ", log.LstdFlags|log.Lshortfile)
	var user entity.UserEntity
	query := u.db.QueryRow(ctx, `SELECT (id, email, password) FROM users WHERE id = $1`, id)
	err := query.Scan(&user)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			logger.Println(pgx.ErrNoRows)
			return entity.UserEntity{}, errors.New("user not found")
		}
		logger.Println(err)
	}
	return user, nil
}
func (u UserRepository) GetAllUSer(ctx context.Context) ([]entity.UserEntity, error) {
	var users []entity.UserEntity
	query, err := u.db.Query(ctx, "SELECT (id, email, username, password) FROM users")
	if err != nil {
		log.Fatal(err)
	}
	for query.Next() {
		var user entity.UserEntity
		err := query.Scan(&user)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				log.Println(pgx.ErrNoRows)
				return users, errors.New("user not found")
			}
			log.Fatal(err)
			return users, err
		}
		users = append(users, user)
	}
	return users, nil
}
func (u UserRepository) CreateUser(ctx context.Context, userEntity entity.UserEntity) (int64, error) {
	var existUser entity.UserEntity
	logger := log.New(os.Stdout, " [UserRepository.go] ", log.LstdFlags|log.Lshortfile)
	err := u.db.QueryRow(ctx, `SELECT * FROM users WHERE email = $1`, userEntity.Email).Scan(&existUser)
	if !reflect.DeepEqual(existUser, entity.UserEntity{}) {
		return -1, errors.New("User already exists")
	}
	var id int64
	passwordHash := hashPassword(userEntity.Password)

	err = u.db.QueryRow(ctx, "INSERT INTO users(password, email) VALUES ($1, $2) RETURNING ID", passwordHash, userEntity.Email).Scan(&id)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			logger.Println(fmt.Sprintf("\nCode: %s\n Message: %s", pgErr.Code, pgErr.Message))
			return -1, errors.New(fmt.Sprintf("\nCode: %s\n Message: %s", pgErr.Code, pgErr.Message))
		}
		logger.Fatal(err)
		return -1, err
	}
	return id, nil
}
func (u UserRepository) UpdateUser(ctx context.Context, userId int, userEntity entity.UserEntity) (int, error) {
	var id int
	existUser, err := u.GetUserById(ctx, userId)
	if err != nil {
		return -1, err
	}
	if reflect.ValueOf(existUser).IsZero() {
		return -1, errors.New("user not found")
	}
	switch {
	case !reflect.ValueOf(userEntity.Email).IsZero() && !reflect.ValueOf(userEntity.Password).IsZero():
		err := u.db.QueryRow(ctx, `UPDATE users SET password = $1, email = $2 WHERE id = $3 RETURNING id`, hashPassword(userEntity.Password), userEntity.Email, userId).Scan(&id)
		if err != nil {
			return -1, err
		}
	case !reflect.ValueOf(userEntity.Email).IsZero():

		err := u.db.QueryRow(ctx, `UPDATE users SET email = $1 WHERE id = $2 RETURNING id`, userEntity.Email, userId).Scan(&id)
		if err != nil {
			return -1, err
		}
	case !reflect.ValueOf(userEntity.Password).IsZero():
		err := u.db.QueryRow(ctx, `UPDATE users SET password = $1 WHERE id = $2 RETURNING id`, hashPassword(userEntity.Password), userId).Scan(&id)
		if err != nil {
			return -1, err
		}

	default:
		return -1, errors.New("data not found")
	}
	return id, nil
}

func hashPassword(password string) string {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), viper.GetInt("SALT"))
	if err != nil {
		log.Fatal(err)
	}

	return string(bytes)
}
func checkPasswordHash(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	if err != nil {
		return false
	}
	return true
}
