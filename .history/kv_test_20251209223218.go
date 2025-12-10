package main

import (
	"math/rand"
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

func BenchmarkRandomGet(b *testing.B) {
	s := NewStore()

	for i := 0; i < 1_000_000; i++ {
		s.Set("k"+strconv.Itoa(i), "v")
	}
	keys := make([]string, 1_000_000)
	for i := range keys {
		keys[i] = "k" + strconv.Itoa(i)
	}

	rnd := rand.New(rand.NewSource(42))

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		k := keys[rnd.Intn(len(keys))]
		s.Get(k)
	}
}
