package main

import (
	"log"
	"net"
	"net/http"
	"strings"
	"time"

	"localshare/config"
	"localshare/handlers"
	"localshare/repository"
	"localshare/services"
)

func main() {
	storageDir, frontendDir, err := config.ResolvePaths()
	if err != nil {
		log.Fatal("не удалось определить пути приложения: ", err)
	}

	db, err := config.ConnectDB()
	if err != nil {
		log.Fatal("не удалось подключиться к MySQL (запущен ли он? выполнен ли database.sql?): ", err)
	}
	defer db.Close()

	repo := repository.NewFileRepository(db)
	users := repository.NewUserRepository(db)
	service, err := services.NewFileServiceWithError(repo, storageDir)
	if err != nil {
		log.Fatal("не удалось подготовить папку файлов: ", err)
	}
	handler := handlers.NewFileHandler(service, users)
	auth := handlers.NewAuthHandler(users)
	admin := handlers.NewAdminHandler(users)

	mux := http.NewServeMux()
	handler.Register(mux)
	auth.Register(mux)
	admin.Register(mux)
	mux.Handle("/", http.FileServer(http.Dir(frontendDir)))

	printAddresses()
	server := &http.Server{Addr: config.ServerAddress(), Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	log.Fatal(server.ListenAndServe())
}

func printAddresses() {
	log.Println("Сервер запущен: " + serverURL("localhost"))

	addrs, _ := net.InterfaceAddrs()
	for _, a := range addrs {
		ipnet, ok := a.(*net.IPNet)
		if ok && !ipnet.IP.IsLoopback() && ipnet.IP.To4() != nil {
			log.Println("Для других компьютеров в сети: " + serverURL(ipnet.IP.String()))
		}
	}
}

func serverURL(host string) string {
	address := config.ServerAddress()
	if strings.HasPrefix(address, ":") {
		return "http://" + host + address
	}
	return "http://" + address
}
