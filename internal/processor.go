package internal

import (
	"fmt"
	"time"

	"go.uber.org/zap"
)

func ProcessImage(filename string) {

	logger, _ := zap.NewProduction()
	defer logger.Sync()

	startTime := time.Now()

	fmt.Printf("--- Processing file: %s ---\n", filename)
	time.Sleep(100 * time.Millisecond)

	logger.Info("Image metadata processed",
		zap.String("filename", filename),
		zap.String("status", "success"),
		zap.Duration("duration", time.Since(startTime)),
		zap.String("developer", "Mini-max-Maxi-min"),
	)
}
