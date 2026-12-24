# LocalShare: установка на Linux

Инструкция для Ubuntu, Debian и похожих дистрибутивов. Команды рассчитаны на обычного пользователя с доступом к `sudo`.

## Шаг 1. Установить Go и MariaDB

Ubuntu / Debian:

```bash
sudo apt update
sudo apt install -y mariadb-server golang-go
sudo systemctl enable --now mariadb
```

Fedora:

```bash
sudo dnf install -y mariadb-server golang
sudo systemctl enable --now mariadb
```

Arch:

```bash
sudo pacman -Syu mariadb go
sudo systemctl enable --now mariadb
```

Проверка:

```bash
go version
mariadb --version
```

## Шаг 2. Создать базу и пользователя

Откройте консоль MariaDB:

```bash
sudo mariadb
```

Выполните:

```sql
CREATE DATABASE IF NOT EXISTS localshare CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
CREATE USER IF NOT EXISTS 'localshare'@'127.0.0.1' IDENTIFIED BY '0000';
GRANT ALL PRIVILEGES ON localshare.* TO 'localshare'@'127.0.0.1';
FLUSH PRIVILEGES;
EXIT;
```

Перейдите в папку проекта, например:

```bash
cd ~/Desktop/LocalShare/LocalShare
```

Создайте таблицы и администратора сайта:

```bash
mariadb -h 127.0.0.1 -u localshare -p0000 < database/database.sql
```

## Шаг 3. Запустить сайт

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

## Доступ с других компьютеров

1. Убедитесь, что компьютеры в одной локальной сети.
2. Откройте порт `8080` в фаерволе, например на Ubuntu:

```bash
sudo ufw allow from 192.168.0.0/16 to any port 8080 proto tcp
```

3. Ученики открывают адрес учителя из строки «Для других компьютеров в сети».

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
