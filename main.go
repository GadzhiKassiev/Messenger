package main

import (
	"log"
	"messenger/config"
	"messenger/database"
	"messenger/server"
)

func main() {
	cfg := config.Load()

	// Создаем фабрику коннекторов
	factory := database.NewFactory()

	// Создаем коннектор
	connector, err := factory.CreateConnector(cfg)
	if err != nil {
		log.Fatal("Ошибка создания коннектора:", err)
	}

	// Подключаемся к БД
	if err := connector.Connect(); err != nil {
		log.Fatal("Ошибка подключения к БД:", err)
	}
	defer connector.Close()

	// Передаем репозитории в сервер
	log.Println("🚀 Запуск сервера...")
	server.Start(cfg, connector)
}
