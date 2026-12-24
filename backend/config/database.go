package config

import (
	"database/sql"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/go-sql-driver/mysql"
)

const (
	DBUser     = "root"
	DBPassword = ""
	DBHost     = "127.0.0.1"
	DBPort     = "3306"
	DBName     = "localshare"

	ServerPort    = ":8080"
	StorageDir    = "../storage"
	FrontendDir   = "../frontend"
	MaxUploadSize = 500 << 20

	// FormData adds a small multipart envelope around the file. The request
	// limit leaves room for that envelope while Upload still enforces the
	// actual file-size limit.
	MaxRequestSize = MaxUploadSize + (1 << 20)
)

func ConnectDB() (*sql.DB, error) {
	dbConfig := mysql.NewConfig()
	dbConfig.User = envOrDefault("LOCALSHARE_DB_USER", DBUser)
	dbConfig.Passwd = envOrDefault("LOCALSHARE_DB_PASSWORD", DBPassword)
	dbConfig.Net = "tcp"
	dbConfig.Addr = net.JoinHostPort(
		envOrDefault("LOCALSHARE_DB_HOST", DBHost),
		envOrDefault("LOCALSHARE_DB_PORT", DBPort),
	)
	dbConfig.DBName = envOrDefault("LOCALSHARE_DB_NAME", DBName)
	dbConfig.ParseTime = true
	dbConfig.Loc = time.Local
	dbConfig.Params = map[string]string{"charset": "utf8mb4"}

	db, err := sql.Open("mysql", dbConfig.FormatDSN())
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

// ResolvePaths makes the application independent of the directory from which
// it is started. Both `go run ./backend` and `cd backend && go run .` are
// supported, as is running a compiled binary from another directory.
func ResolvePaths() (storageDir, frontendDir string, err error) {
	if storage, frontend := os.Getenv("LOCALSHARE_STORAGE_DIR"), os.Getenv("LOCALSHARE_FRONTEND_DIR"); storage != "" || frontend != "" {
		if storage == "" || frontend == "" {
			return "", "", fmt.Errorf("LOCALSHARE_STORAGE_DIR and LOCALSHARE_FRONTEND_DIR must be set together")
		}
		return absoluteDir(storage), absoluteDir(frontend), nil
	}

	workingDir, err := os.Getwd()
	if err != nil {
		return "", "", err
	}
	candidates := []string{workingDir, filepath.Dir(workingDir)}
	if executable, executableErr := os.Executable(); executableErr == nil {
		executableDir := filepath.Dir(executable)
		candidates = append(candidates, executableDir, filepath.Dir(executableDir))
	}

	seen := make(map[string]struct{}, len(candidates))
	for _, root := range candidates {
		root, err = filepath.Abs(root)
		if err != nil {
			continue
		}
		if _, ok := seen[root]; ok {
			continue
		}
		seen[root] = struct{}{}
		frontend := filepath.Join(root, "frontend")
		storage := filepath.Join(root, "storage")
		// The storage directory is created by the service on startup, so it is
		// valid for it not to exist yet. The frontend directory is required to
		// identify the project root.
		if isDirectory(frontend) {
			return storage, frontend, nil
		}
	}

	return "", "", fmt.Errorf("не найдены папки frontend и storage; запустите сервер из корня проекта или задайте LOCALSHARE_FRONTEND_DIR и LOCALSHARE_STORAGE_DIR")
}

func absoluteDir(path string) string {
	if absolute, err := filepath.Abs(path); err == nil {
		return absolute
	}
	return filepath.Clean(path)
}

func isDirectory(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

// ServerAddress accepts either the default ":8080" form or a plain port such
// as "8080" from the environment.
func ServerAddress() string {
	address := strings.TrimSpace(os.Getenv("LOCALSHARE_PORT"))
	if address == "" {
		return ServerPort
	}
	if !strings.Contains(address, ":") {
		return ":" + address
	}
	return address
}
