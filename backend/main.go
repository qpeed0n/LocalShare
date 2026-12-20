package main

import (
	"log"
	"net"
	"net/http"

	"localshare/config"
	"localshare/handlers"
	"localshare/repository"
	"localshare/services"
)

func main() {

	db, err := config.ConnectDB()
	if err != nil {
		log.Fatal("не удалось подключиться к MySQL (запущен ли он? выполнен ли database.sql?): ", err)
	}
	defer db.Close()

	repo := repository.NewFileRepository(db)
	service := services.NewFileService(repo, config.StorageDir)
	handler := handlers.NewFileHandler(service)

	mux := http.NewServeMux()
	handler.Register(mux)
	mux.Handle("/", http.FileServer(http.Dir(config.FrontendDir)))

	printAddresses()
	log.Fatal(http.ListenAndServe(config.ServerPort, mux))
}

func printAddresses() {
	log.Println("Сервер запущен: http://localhost" + config.ServerPort)

	addrs, _ := net.InterfaceAddrs()
	for _, a := range addrs {
		ipnet, ok := a.(*net.IPNet)
		if ok && !ipnet.IP.IsLoopback() && ipnet.IP.To4() != nil {
			log.Println("Для других компьютеров в сети: http://" + ipnet.IP.String() + config.ServerPort)
		}
	}
}