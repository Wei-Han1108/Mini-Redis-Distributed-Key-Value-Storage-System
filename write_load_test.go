package main

import (
	"fmt"
	"sync"
	"testing"
)

func TestHeavyWriteContention(t *testing.T) {
	s := NewStore()

	var wg sync.WaitGroup
	for i := 0; i < 500; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < 50000; j++ {
				s.Set("k", "v") // 所有 goroutine 写同一个 key
			}
		}(i)
	}
	wg.Wait()

	fmt.Println("done")
}
