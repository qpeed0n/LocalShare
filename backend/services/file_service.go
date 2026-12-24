package services

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"localshare/config"
	"localshare/models"
	"localshare/repository"
)

var (
	ErrInvalidFilename = errors.New("invalid filename")
	ErrFileTooLarge    = errors.New("file is too large")
)

type FileService struct {
	repo       *repository.FileRepository
	storageDir string
}

// NewFileService keeps the original constructor API for callers that do not
// need to inspect directory-creation errors. The server uses
// NewFileServiceWithError below so startup failures remain visible.
func NewFileService(repo *repository.FileRepository, storageDir string) *FileService {
	service, err := NewFileServiceWithError(repo, storageDir)
	if err != nil {
		return &FileService{repo: repo, storageDir: storageDir}
	}
	return service
}

func NewFileServiceWithError(repo *repository.FileRepository, storageDir string) (*FileService, error) {
	if err := os.MkdirAll(storageDir, 0755); err != nil {
		return nil, fmt.Errorf("создание папки хранения: %w", err)
	}
	return &FileService{repo: repo, storageDir: storageDir}, nil
}

func (s *FileService) Upload(file multipart.File, header *multipart.FileHeader, userID int64) (*models.File, error) {
	if file == nil || header == nil {
		return nil, ErrInvalidFilename
	}
	name, err := cleanFilename(header.Filename)
	if err != nil {
		return nil, err
	}

	storedName, err := randomStoredName(name)
	if err != nil {
		return nil, err
	}

	dst, err := os.OpenFile(s.PathOf(storedName), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return nil, err
	}
	size, err := io.Copy(dst, io.LimitReader(file, config.MaxUploadSize+1))
	closeErr := dst.Close()
	if err != nil || closeErr != nil {
		os.Remove(s.PathOf(storedName))
		if err != nil {
			return nil, err
		}
		return nil, closeErr
	}
	if size > config.MaxUploadSize {
		os.Remove(s.PathOf(storedName))
		return nil, ErrFileTooLarge
	}

	f := &models.File{
		Name:       name,
		StoredName: storedName,
		Size:       size,
		UserID:     userID,
	}
	if err := s.repo.Create(f); err != nil {
		os.Remove(s.PathOf(storedName))
		return nil, err
	}
	return f, nil
}

func (s *FileService) GetAll(userID int64, since time.Time, allUsers bool) ([]models.File, error) {
	return s.repo.GetAll(userID, since, allUsers)
}

func (s *FileService) GetByID(id int64) (*models.File, error) {
	return s.repo.GetByID(id)
}

func (s *FileService) Delete(id int64) error {
	f, err := s.repo.GetByID(id)
	if err != nil {
		return err
	}
	if err := s.repo.Delete(id); err != nil {
		return err
	}
	if err := os.Remove(s.PathOf(f.StoredName)); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("удаление файла из хранилища: %w", err)
	}
	return nil
}

func (s *FileService) PathOf(storedName string) string {
	base := filepath.Base(storedName)
	if base == "" || base == "." || base == ".." {
		base = ".invalid-stored-name"
	}
	return filepath.Join(s.storageDir, base)
}

func randomStoredName(originalName string) (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("генерация имени файла: %w", err)
	}
	return hex.EncodeToString(b) + filepath.Ext(filepath.Base(originalName)), nil
}

func cleanFilename(originalName string) (string, error) {
	name := filepath.Base(strings.ReplaceAll(originalName, "\\", "/"))
	if name == "." || name == ".." || strings.TrimSpace(name) == "" || strings.ContainsRune(name, 0) || !utf8.ValidString(name) || utf8.RuneCountInString(name) > 255 {
		return "", ErrInvalidFilename
	}
	return name, nil
}
