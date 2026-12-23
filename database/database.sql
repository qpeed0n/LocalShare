CREATE DATABASE IF NOT EXISTS localshare
    CHARACTER SET utf8mb4
    COLLATE utf8mb4_unicode_ci;

USE localshare;

CREATE TABLE IF NOT EXISTS files (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    name VARCHAR(255) NOT NULL,
    stored_name VARCHAR(255) NOT NULL,
    size BIGINT UNSIGNED NOT NULL,
    uploaded_at DATETIME NOT NULL,
    PRIMARY KEY (id),
    UNIQUE KEY unique_stored_name (stored_name)
);
