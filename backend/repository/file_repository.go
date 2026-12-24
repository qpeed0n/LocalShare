package repository

import (
	"database/sql"
	"time"

	"localshare/models"
)

type FileRepository struct {
	db *sql.DB
}

func NewFileRepository(db *sql.DB) *FileRepository {
	return &FileRepository{db: db}
}

func (r *FileRepository) Create(f *models.File) error {
	f.UploadedAt = time.Now()
	result, err := r.db.Exec(
		"INSERT INTO files (name, stored_name, size, uploaded_at, user_id) VALUES (?, ?, ?, ?, ?)",
		f.Name, f.StoredName, f.Size, f.UploadedAt, f.UserID)
	if err != nil {
		return err
	}
	f.ID, err = result.LastInsertId()
	return err
}

func (r *FileRepository) GetAll(userID int64, since time.Time, allUsers bool) ([]models.File, error) {
	query := "SELECT id, name, stored_name, size, uploaded_at, user_id FROM files WHERE uploaded_at >= ?"
	args := []any{since}
	if !allUsers {
		query += " AND user_id = ?"
		args = append(args, userID)
	}
	query += " ORDER BY id DESC"
	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	files := []models.File{}
	for rows.Next() {
		var f models.File
		if err := rows.Scan(&f.ID, &f.Name, &f.StoredName, &f.Size, &f.UploadedAt, &f.UserID); err != nil {
			return nil, err
		}
		files = append(files, f)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return files, nil
}

func (r *FileRepository) GetByID(id int64) (*models.File, error) {
	var f models.File
	err := r.db.QueryRow("SELECT id, name, stored_name, size, uploaded_at, user_id FROM files WHERE id = ?", id).
		Scan(&f.ID, &f.Name, &f.StoredName, &f.Size, &f.UploadedAt, &f.UserID)
	if err != nil {
		return nil, err
	}
	return &f, nil
}

func (r *FileRepository) Delete(id int64) error {
	result, err := r.db.Exec("DELETE FROM files WHERE id = ?", id)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return sql.ErrNoRows
	}
	return nil
}
