# LocalShare: установка на Windows

Эта инструкция для неподготовленного компьютера с Windows 10 или Windows 11. Программы Go и MariaDB будут установлены с официальных сайтов.

## Что понадобится

1. Папка проекта `LocalShare`, скопированная на компьютер. В примере она лежит в `C:\Users\Ученик\Desktop\LocalShare\LocalShare`.
2. Интернет на первом запуске.
3. Права администратора Windows для установки программ.

## Шаг 1. Установить Go

1. Откройте https://go.dev/dl/.
2. Скачайте установщик для Windows (`go1.x.x.windows-amd64.msi` для обычного компьютера).
3. Запустите файл и нажимайте «Next» до завершения.
4. Откройте **PowerShell** через меню «Пуск» и проверьте:

```powershell
go version
```

Должна появиться строка вида `go version go1.xx.x windows/amd64`.

## Шаг 2. Установить MariaDB

1. Откройте https://mariadb.org/download/?t=mariadb&p=mariadb&r=11.4.
2. Выберите **Windows** и скачайте MSI-установщик 64 bit.
3. Запустите установщик. При выборе компонентов оставьте **MariaDB Server** и **MariaDB Client**.
4. На экране `Account settings` задайте пароль для пользователя `root`, например `root1234`, и обязательно запомните его. Поставьте галочку «Use the same password for root and anonymous account» только если установщик предлагает её; при первом запуске проще задать один пароль `root1234`.
5. Завершите установку.

Проверить установку можно в PowerShell:

```powershell
& "C:\Program Files\MariaDB 11.4\bin\mariadb.exe" --version
```

Если папка называется иначе, откройте `C:\Program Files` и найдите папку `MariaDB ...`.

## Шаг 3. Открыть PowerShell в папке проекта

1. Откройте папку `LocalShare\LocalShare` в Проводнике.
2. Нажмите на адресную строку сверху, введите `powershell` и нажмите Enter.
3. Проверьте, что вы в нужной папке:

```powershell
dir database\database.sql
```

Должна отобразиться строка с файлом `database.sql`.

## Шаг 4. Создать пользователя и базу LocalShare

В PowerShell выполните команду, заменив `root1234` на пароль, который задали при установке MariaDB:

```powershell
& "C:\Program Files\MariaDB 11.4\bin\mariadb.exe" -u root -proot1234
```

Между `-p` и паролем **не должно быть пробела**. Если появится приглашение `MariaDB>`, введите по очереди:

```sql
CREATE DATABASE IF NOT EXISTS localshare CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
CREATE USER IF NOT EXISTS 'localshare'@'127.0.0.1' IDENTIFIED BY '0000';
GRANT ALL PRIVILEGES ON localshare.* TO 'localshare'@'127.0.0.1';
FLUSH PRIVILEGES;
EXIT;
```

Пользователь `localshare` с паролем `0000` нужен только для работы LocalShare. Он не совпадает с логином и паролем сайта `admin / admin`.

Теперь создайте таблицы и администратора сайта:

```powershell
Get-Content database\database.sql -Raw -Encoding UTF8 | & "C:\Program Files\MariaDB 11.4\bin\mariadb.exe" -h 127.0.0.1 -u localshare -p0000
```

Если команда выполнилась без ошибок, база готова.

## Шаг 5. Запустить сайт

В том же окне PowerShell:

```powershell
cd backend
$env:LOCALSHARE_DB_USER = "localshare"
$env:LOCALSHARE_DB_PASSWORD = "0000"
go run .
```

Когда появится строка `Сервер запущен: http://localhost:8080`, откройте браузер:

```text
http://127.0.0.1:8080/
```

Окно PowerShell не закрывайте. Чтобы остановить сервер, нажмите `Ctrl+C`.

## Если MariaDB не запустилась

Откройте «Диспетчер задач» → «Службы» (`Ctrl+Shift+Esc`, вкладка «Службы»), найдите `MariaDB` и нажмите «Запустить». Либо выполните в PowerShell от имени администратора:

```powershell
Start-Service MariaDB
```

## Если порт 8080 занят

Запустите сервер на другом порту:

```powershell
$env:LOCALSHARE_PORT = "8081"
go run .
```

Откройте `http://127.0.0.1:8081/`.

## Если ученики не открывают адрес учителя

1. Компьютер учителя и учеников должны быть в одной локальной сети или Wi-Fi.
2. Учитель запускает сервер и смотрит строку «Для других компьютеров в сети», например `http://192.168.0.14:8080`.
3. Ученики открывают именно этот адрес.
4. В «Брандмауэре Windows» разрешите входящее подключение для порта `8080` (Протокол TCP) для Private network.

## Проверка базы данных

```powershell
& "C:\Program Files\MariaDB 11.4\bin\mariadb.exe" -h 127.0.0.1 -u localshare -p0000 localshare
```

Введите:

```sql
SELECT id, name, size, uploaded_at, user_id FROM files;
SELECT id, first_name, last_name, login, role FROM users;
EXIT;
```

Сами загруженные файлы лежат в папке `storage` внутри папки проекта.
