package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/go-sql-driver/mysql"
	"github.com/hello-zhangkaiping/campus-apply-tracker/internal/model"
)

var ErrNotFound = errors.New("record not found")
var ErrDuplicateUsername = errors.New("duplicate username")

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

// Create 插入一个新用户，返回自增 id
// passwordHash 必须是已经 bcrypt 过的，不能接收明文密码
func (r *UserRepository) Create(ctx context.Context, username, passwordHash, role string) (int64, error) {
	res, err := r.db.ExecContext(ctx,
		`INSERT INTO users (username, password_hash, role) VALUES (?, ? , ?)`,
		username, passwordHash, role,
	)
	if err != nil {
		var mysqlErr *mysql.MySQLError
		if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
			return 0, ErrDuplicateUsername
		}
		return 0, err
	}
	return res.LastInsertId()
}

func (r *UserRepository) GetByUsername(ctx context.Context, username string) (*model.User, error) {
	return r.queryOne(ctx,
		`SELECT id, username, password_hash, role FROM users WHERE username = ?`,
		username,
	)
}

func (r *UserRepository) GetByID(ctx context.Context, id int64) (*model.User, error) {
	return r.queryOne(ctx,
		`SELECT id, username, password_hash, role FROM users WHERE id = ?`,
		id,
	)
}

func (r *UserRepository) queryOne(ctx context.Context, query string, args ...any) (*model.User, error) {
	var user model.User
	err := r.db.QueryRowContext(ctx, query, args...).
		Scan(&user.ID, &user.Username, &user.PasswordHash, &user.Role)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &user, nil
}
