package main

import (
	"fmt"

	"github.com/spf13/viper"
	"go.uber.org/zap"
)

func main() {

	logger, _ := zap.NewDevelopment()
	defer logger.Sync()

	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")
	if err := viper.ReadInConfig(); err != nil {
		logger.Fatal("Не вдалося прочитати файл конфігурації", zap.Error(err))
	}

	name := viper.GetString("app_name")
	port := viper.GetInt("server.port")
	env := viper.GetString("environment")

	logger.Info("Конфігурацію завантажено успішно",
		zap.String("app", name),
		zap.Int("port", port),
		zap.String("env", env),
	)

	fmt.Printf("\n--- Сервіс %s запущено на порту %d [%s] ---\n", name, port, env)
}
