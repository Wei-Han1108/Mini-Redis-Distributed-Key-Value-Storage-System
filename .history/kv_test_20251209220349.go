package main

import (
	"strconv"
	"testing"
)

func BenchmarkStoreSet(b *testing.B) {
	s := NewStore()
	for i := 0; i < b.N; i++ {
		s.Set("key"+strconv.Itoa(i), "value")
	}
}

func BenchmarkStoreGet(b *testing.B) {
	s := NewStore()
	for i := 0; i < 100000; i++ {
		s.Set("key"+strconv.Itoa(i), "value")
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s.Get("key100")
	}
}
