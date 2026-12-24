package models

import "time"

type File struct {
	ID         int64     `json:"id"`
	Name       string    `json:"name"`
	Size       int64     `json:"size"`
	UploadedAt time.Time `json:"uploaded_at"`

	StoredName string `json:"-"`
	UserID     int64  `json:"user_id"`
}
