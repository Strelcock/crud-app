package postgres

import (
	"autocrud/internal/domain/users"
	"context"
	"database/sql"
	"time"
)

type user struct {
	ID           int64          `db:"id"`
	Email        string         `db:"email"`
	PasswordHash string         `db:"password_hash"`
	FullName     *string        `db:"full_name"`
	Phone        *string        `db:"phone"`
	Role         users.UserRole `db:"role"`
	IsActive     bool           `db:"is_active"`
	CreatedAt    time.Time      `db:"created_at"`
	UpdatedAt    time.Time      `db:"updated_at"`
	LastLoginAt  *time.Time     `db:"last_login_at"`
}

func (r *UserDB) Create(ctx context.Context, u *users.User) (*users.User, error) {
	query := `
        INSERT INTO users (email, password_hash, full_name, phone, role, is_active, created_at, updated_at)
        VALUES (:email, :password_hash, :full_name, :phone, :role, :is_active, :created_at, :updated_at)
        RETURNING id
    `

	now := time.Now()
	dbUser := user{
		Email:        u.Email,
		PasswordHash: u.PasswordHash,
		FullName:     u.FullName,
		Phone:        u.Phone,
		Role:         u.Role,
		IsActive:     u.IsActive,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	stmt, err := r.DB.PrepareNamedContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer stmt.Close()

	err = stmt.GetContext(ctx, &u.ID, dbUser)
	if err != nil {
		return nil, err
	}

	u.CreatedAt = now
	u.UpdatedAt = now

	return u, nil
}

func (r *UserDB) GetByEmail(ctx context.Context, email string) (*users.User, error) {
	query := `
        SELECT id, email, password_hash, full_name, phone, role, is_active, 
               created_at, updated_at, last_login_at
        FROM users
        WHERE email = $1
    `

	var dbUser user
	err := r.DB.GetContext(ctx, &dbUser, query, email)
	if err != nil {
		return nil, err
	}

	return toUser(&dbUser), nil
}

func toUser(u *user) *users.User {
	return &users.User{
		ID:           u.ID,
		Email:        u.Email,
		PasswordHash: u.PasswordHash,
		FullName:     u.FullName,
		Phone:        u.Phone,
		Role:         u.Role,
		IsActive:     u.IsActive,
		CreatedAt:    u.CreatedAt,
		UpdatedAt:    u.UpdatedAt,
	}
}

func (r *UserDB) Update(ctx context.Context, u *users.User) error {
	query := `
        UPDATE users 
        SET email = :email,
            password_hash = :password_hash,
            full_name = :full_name,
            phone = :phone,
            role = :role,
            is_active = :is_active,
            updated_at = :updated_at
        WHERE id = :id
    `

	dbUser := user{
		ID:           u.ID,
		Email:        u.Email,
		PasswordHash: u.PasswordHash,
		FullName:     u.FullName,
		Phone:        u.Phone,
		Role:         u.Role,
		IsActive:     u.IsActive,
		UpdatedAt:    time.Now(),
	}

	result, err := r.DB.NamedExecContext(ctx, query, dbUser)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return sql.ErrNoRows
	}

	u.UpdatedAt = dbUser.UpdatedAt

	return nil
}

func (r *UserDB) Delete(ctx context.Context, id int64) error {
	query := `DELETE FROM users WHERE id = $1`

	result, err := r.DB.ExecContext(ctx, query, id)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return sql.ErrNoRows
	}

	return nil
}

func (r *UserDB) List(ctx context.Context, limit, offset int) ([]*users.User, error) {
	query := `
        SELECT id, email, password_hash, full_name, phone, role, is_active,
               created_at, updated_at, last_login_at
        FROM users
        ORDER BY id
        LIMIT $1 OFFSET $2
    `

	var dbUsers []user
	err := r.DB.SelectContext(ctx, &dbUsers, query, limit, offset)
	if err != nil {
		return nil, err
	}

	result := make([]*users.User, len(dbUsers))
	for i := range dbUsers {
		result[i] = toUser(&dbUsers[i])
	}

	return result, nil
}
