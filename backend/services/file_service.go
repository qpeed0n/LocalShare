package services

import (
	"crypto/rand"
	"encoding/hex"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"

	"localshare/models"
	"localshare/repository"
)

type FileService struct {
	repo       *repository.FileRepository
	storageDir string
}

func NewFileService(repo *repository.FileRepository, storageDir string) *FileService {
	os.MkdirAll(storageDir, 0755)
	return &FileService{repo: repo, storageDir: storageDir}
}

func (s *FileService) Upload(file multipart.File, header *multipart.FileHeader) (*models.File, error) {

	storedName := randomName() + filepath.Ext(header.Filename)

	dst, err := os.Create(s.PathOf(storedName))
	if err != nil {
		return nil, err
	}
	size, err := io.Copy(dst, file)
	dst.Close()
	if err != nil {
		os.Remove(s.PathOf(storedName))
		return nil, err
	}

	f := &models.File{
		Name:       filepath.Base(header.Filename),
		StoredName: storedName,
		Size:       size,
	}
	if err := s.repo.Create(f); err != nil {
		os.Remove(s.PathOf(storedName))
		return nil, err
	}
	return f, nil
}

func (s *FileService) GetAll() ([]models.File, error) {
	return s.repo.GetAll()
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
	os.Remove(s.PathOf(f.StoredName))
	return nil
}

func (s *FileService) PathOf(storedName string) string {
	return filepath.Join(s.storageDir, storedName)
}

func randomName() string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b)
}