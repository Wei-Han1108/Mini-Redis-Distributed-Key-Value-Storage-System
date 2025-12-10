package main

import (
	"fmt"
	"net"
	"sync"
	"testing"
)

func TestConcurrentClients(t *testing.T) {
	const clients = 500
	var wg sync.WaitGroup

	for i := 0; i < clients; i++ {
		wg.Add(1)
		errCh := make(chan error, 1)
		go func(id int) {
			defer wg.Done()

			conn, err := net.Dial("tcp", "127.0.0.1:6380")
			if err != nil {
				errCh <- err
				return
			}
			defer conn.Close()

			for j := 0; j < 1000; j++ {
				fmt.Fprintf(conn, "SET k%d v%d\n", id, j)
				fmt.Fprintf(conn, "GET k%d\n", id)
			}
		}(i)

		select {
		case err := <-errCh:
			t.Fatal(err)
		default:
		}
	}

	wg.Wait()
}
