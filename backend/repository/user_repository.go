package repository

import (
	"database/sql"
	"time"

	"localshare/models"
)

type UserRepository struct{ db *sql.DB }

func NewUserRepository(db *sql.DB) *UserRepository { return &UserRepository{db: db} }

func (r *UserRepository) Create(user *models.SessionUser) error {
	user.CreatedAt = time.Now()
	role := user.Role
	if role == "" {
		role = "user"
	}
	result, err := r.db.Exec(`INSERT INTO users (first_name, last_name, login, password_hash, role, created_at) VALUES (?, ?, ?, ?, ?, ?)`, user.FirstName, user.LastName, user.Login, user.PasswordHash, role, user.CreatedAt)
	if err != nil {
		return err
	}
	user.ID, err = result.LastInsertId()
	return err
}

func (r *UserRepository) ByLogin(login string) (*models.SessionUser, error) {
	var user models.SessionUser
	err := r.db.QueryRow(`SELECT id, first_name, last_name, login, password_hash, role, created_at FROM users WHERE login = ?`, login).Scan(&user.ID, &user.FirstName, &user.LastName, &user.Login, &user.PasswordHash, &user.Role, &user.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepository) ByID(id int64) (*models.SessionUser, error) {
	var user models.SessionUser
	err := r.db.QueryRow(`SELECT id, first_name, last_name, login, password_hash, role, created_at FROM users WHERE id = ?`, id).Scan(&user.ID, &user.FirstName, &user.LastName, &user.Login, &user.PasswordHash, &user.Role, &user.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepository) List() ([]models.User, error) {
	rows, err := r.db.Query(`SELECT id, first_name, last_name, login, role, created_at FROM users ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	users := []models.User{}
	for rows.Next() {
		var user models.User
		if err := rows.Scan(&user.ID, &user.FirstName, &user.LastName, &user.Login, &user.Role, &user.CreatedAt); err != nil {
			return nil, err
		}
		users = append(users, user)
	}
	return users, rows.Err()
}

func (r *UserRepository) CreateSession(token string, userID int64, expiresAt time.Time) error {
	_, err := r.db.Exec(`INSERT INTO sessions (token, user_id, expires_at) VALUES (?, ?, ?)`, token, userID, expiresAt)
	return err
}

func (r *UserRepository) UserBySession(token string) (*models.SessionUser, error) {
	var user models.SessionUser
	err := r.db.QueryRow(`SELECT u.id, u.first_name, u.last_name, u.login, u.password_hash, u.role, u.created_at FROM sessions s JOIN users u ON u.id = s.user_id WHERE s.token = ? AND s.expires_at > NOW()`, token).Scan(&user.ID, &user.FirstName, &user.LastName, &user.Login, &user.PasswordHash, &user.Role, &user.CreatedAt)
	return &user, err
}

func (r *UserRepository) DeleteSession(token string) error {
	_, err := r.db.Exec(`DELETE FROM sessions WHERE token = ?`, token)
	return err
}
