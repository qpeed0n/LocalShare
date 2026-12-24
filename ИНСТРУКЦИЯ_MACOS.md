# LocalShare: установка на macOS

Инструкция для компьютера с macOS, на котором ещё не установлены Go и MariaDB.

## Шаг 1. Установить Homebrew

Откройте «Терминал» или iTerm:

```bash
/bin/bash -c "$(curl -fsSL https://raw.githubusercontent.com/Homebrew/install/HEAD/install.sh)"
```

Если Homebrew уже есть, переходите к следующему шагу.

## Шаг 2. Установить Go и MariaDB

```bash
brew install go mariadb
brew services start mariadb
```

Проверка:

```bash
go version
mariadb --version
```

## Шаг 3. Создать базу и пользователя

Перейдите в папку проекта:

```bash
cd ~/Desktop/LocalShare/LocalShare
```

Откройте MariaDB от имени администратора:

```bash
sudo mariadb
```

Когда появится приглашение `MariaDB>`, выполните:

```sql
CREATE DATABASE IF NOT EXISTS localshare CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
CREATE USER IF NOT EXISTS 'localshare'@'127.0.0.1' IDENTIFIED BY '0000';
GRANT ALL PRIVILEGES ON localshare.* TO 'localshare'@'127.0.0.1';
FLUSH PRIVILEGES;
EXIT;
```

Создайте таблицы и администратора сайта:

```bash
mariadb -h 127.0.0.1 -u localshare -p0000 < database/database.sql
```

## Шаг 4. Запустить сайт

```bash
cd backend
LOCALSHARE_DB_USER=localshare LOCALSHARE_DB_PASSWORD=0000 go run .
```

Откройте `http://127.0.0.1:8080/`. Окно терминала оставьте открытым.

## Если порт 8080 занят

```bash
LOCALSHARE_PORT=8081 LOCALSHARE_DB_USER=localshare LOCALSHARE_DB_PASSWORD=0000 go run .
```

Откройте `http://127.0.0.1:8081/`.

## Проверка базы данных

```bash
mariadb -h 127.0.0.1 -u localshare -p0000 localshare
```

```sql
SELECT id, name, size, uploaded_at, user_id FROM files;
SELECT id, first_name, last_name, login, role FROM users;
EXIT;
```

Сами файлы лежат в папке `storage` внутри папки проекта.
