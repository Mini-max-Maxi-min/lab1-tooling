package main

import (
	"fmt"
	"net/http"
	_ "net/http/pprof"
	"sync"
	"time"

	"github.com/spf13/viper"
	"go.uber.org/zap"
)

var (
	leakData [][]byte
	stats    = make(map[string]int)
	mu       sync.Mutex
)

func main() {
	logger, _ := zap.NewDevelopment()
	defer logger.Sync()

	go func() {
		if err := http.ListenAndServe("localhost:6060", nil); err != nil {
			logger.Error("Pprof error", zap.Error(err))
		}
	}()

	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")
	if err := viper.ReadInConfig(); err != nil {
		logger.Fatal("Config error", zap.Error(err))
	}

	name := viper.GetString("app_name")
	port := viper.GetInt("server.port")
	env := viper.GetString("environment")

	logger.Info("Config loaded",
		zap.String("app", name),
		zap.Int("port", port),
		zap.String("env", env),
	)

	fmt.Printf("\n--- Service %s started on port %d [%s] ---\n", name, port, env)

	go func() {
		for {
			chunk := make([]byte, 1024*50)
			leakData = append(leakData, chunk)

			go func() {
				stats["requests"]++
			}()

			time.Sleep(500 * time.Millisecond)
		}
	}()

	select {}
}
