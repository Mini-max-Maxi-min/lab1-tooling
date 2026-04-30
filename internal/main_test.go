package internal

import (
	"crypto/sha256"
	"testing"
)

func BenchmarkCPU(b *testing.B) {
	for i := 0; i < b.N; i++ {
		data := []byte("fix results")
		for j := 0; j < 1000; j++ {
			sha256.Sum256(data)
		}
	}
}
