package main

import (
	"crypto/sha256"
	"testing"
)

func BenchmarkCPUIntensive(b *testing.B) {
	for i := 0; i < b.N; i++ {
		// Обчислення хешу — це важка операція для CPU
		data := []byte("some random data to hash")
		for j := 0; j < 100; j++ {
			sha256.Sum256(data)
		}
	}
}
