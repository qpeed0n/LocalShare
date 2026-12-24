CREATE DATABASE IF NOT EXISTS localshare
    CHARACTER SET utf8mb4
    COLLATE utf8mb4_unicode_ci;

USE localshare;

CREATE TABLE IF NOT EXISTS users (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    first_name VARCHAR(100) NOT NULL,
    last_name VARCHAR(100) NOT NULL,
    login VARCHAR(100) NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    role ENUM('user', 'admin') NOT NULL DEFAULT 'user',
    created_at DATETIME NOT NULL,
    PRIMARY KEY (id),
    UNIQUE KEY unique_login (login)
);

CREATE TABLE IF NOT EXISTS sessions (
    token CHAR(64) NOT NULL,
    user_id BIGINT UNSIGNED NOT NULL,
    expires_at DATETIME NOT NULL,
    PRIMARY KEY (token),
    KEY sessions_user_id (user_id),
    CONSTRAINT sessions_user_fk FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS files (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    name VARCHAR(255) NOT NULL,
    stored_name VARCHAR(255) NOT NULL,
    size BIGINT UNSIGNED NOT NULL,
    uploaded_at DATETIME NOT NULL,
    user_id BIGINT UNSIGNED NULL,
    PRIMARY KEY (id),
    UNIQUE KEY unique_stored_name (stored_name),
    KEY files_user_id (user_id),
    CONSTRAINT files_user_fk FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE SET NULL
);

INSERT INTO users (first_name, last_name, login, password_hash, role, created_at)
VALUES ('Администратор', 'LocalShare', 'admin', '$2a$10$6Hn6IHBQ8gNJcY46UawHquZbViTkk0WC6MGlyEjxLtk8T7QCTjiJy', 'admin', NOW())
ON DUPLICATE KEY UPDATE role = 'admin';
