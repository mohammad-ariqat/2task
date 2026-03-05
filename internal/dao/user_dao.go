package dao

import (
	"context"
	"database/sql"

	"github.com/mohammad_ariqat/go-rest-api/internal/model"
)

type UserDAO interface {
	Create(ctx context.Context, user *model.User) error
	GetByID(ctx context.Context, id int64) (*model.User, error)
	GetByEmail(ctx context.Context, email string) (*model.User, error)
	GetAll(ctx context.Context) ([]model.User, error)
}

type userDAO struct {
	db *sql.DB
}

func NewUserDAO(db *sql.DB) UserDAO {
	return &userDAO{db: db}
}

func (d *userDAO) Create(ctx context.Context, user *model.User) error {
	query := "INSERT INTO users (name, email, password, role, created_at) VALUES (?, ?, ?, ?, NOW())"
	result, err := d.db.ExecContext(ctx, query, user.Name, user.Email, user.Password, user.Role)
	if err != nil {
		return err
	}

	id, _ := result.LastInsertId()
	user.ID = id
	return nil
}

func (d *userDAO) GetByID(ctx context.Context, id int64) (*model.User, error) {
	query := "SELECT id, name, email, role, created_at FROM users WHERE id = ?"
	row := d.db.QueryRowContext(ctx, query, id)
	var user model.User
	err := row.Scan(&user.ID, &user.Name, &user.Email, &user.Role, &user.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (d *userDAO) GetByEmail(ctx context.Context, email string) (*model.User, error) {
	query := "SELECT id, name, email, password, role, created_at FROM users WHERE email = ?"
	row := d.db.QueryRowContext(ctx, query, email)
	var user model.User
	err := row.Scan(&user.ID, &user.Name, &user.Email, &user.Password, &user.Role, &user.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (d *userDAO) GetAll(ctx context.Context) ([]model.User, error) {
	query := "SELECT id, name, email, role, created_at FROM users"
	rows, err := d.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []model.User
	for rows.Next() {
		var u model.User
		if err := rows.Scan(&u.ID, &u.Name, &u.Email, &u.Role, &u.CreatedAt); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, nil
}
