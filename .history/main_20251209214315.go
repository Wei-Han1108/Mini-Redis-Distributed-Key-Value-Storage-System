package main

import "sync/atomic"

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"os"
	"strings"
	"sync"
)

// Store 是线程安全的 KV 存储
type Store struct {
	mu   sync.RWMutex
	data map[string]string
	// metrics
	totalGets uint64
	totalSets uint64
	totalDels uint64
}

func NewStore() *Store {
	return &Store{
		data: make(map[string]string),
	}
}

func (s *Store) Get(key string) (string, bool) {
	atomic.AddUint64(&s.totalGets, 1)
	s.mu.RLock()
	defer s.mu.RUnlock()
	v, ok := s.data[key]
	return v, ok
}

func (s *Store) Set(key, value string) {
	atomic.AddUint64(&s.totalSets, 1)
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data[key] = value
}

func (s *Store) Del(key string) int {
	atomic.AddUint64(&s.totalDels, 1)
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.data[key]; ok {
		delete(s.data, key)
		return 1
	}
	return 0
}

func (s *Store) Keys() []string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	keys := make([]string, 0, len(s.data))
	for k := range s.data {
		keys = append(keys, k)
	}
	return keys
}

func main() {
	addr := ":6380" // 类似 Redis 默认 6379，这里用 6380
	store := NewStore()

	l, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatalf("listen error: %v", err)
	}
	log.Printf("KV server listening on %s", addr)

	for {
		conn, err := l.Accept()
		if err != nil {
			log.Printf("accept error: %v", err)
			continue
		}
		log.Printf("new connection from %s", conn.RemoteAddr())
		go handleConn(conn, store)
	}
}

func handleConn(conn net.Conn, store *Store) {
	defer func() {
		log.Printf("connection closed: %s", conn.RemoteAddr())
		conn.Close()
	}()

	reader := bufio.NewScanner(conn)

	// 提示一下（可选）
	fmt.Fprintln(conn, "Simple KV Server. Commands: SET/GET/DEL/KEYS/QUIT")

	for reader.Scan() {
		line := strings.TrimSpace(reader.Text())
		if line == "" {
			continue
		}

		parts := strings.Fields(line)
		cmd := strings.ToUpper(parts[0])

		switch cmd {
		case "SET":
			// SET key value
			if len(parts) < 3 {
				fmt.Fprintln(conn, "ERR usage: SET key value")
				continue
			}
			key := parts[1]
			// 简化：不支持带空格的 value
			value := parts[2]
			store.Set(key, value)
			fmt.Fprintln(conn, "OK")

		case "GET":
			// GET key
			if len(parts) != 2 {
				fmt.Fprintln(conn, "ERR usage: GET key")
				continue
			}
			key := parts[1]
			if v, ok := store.Get(key); ok {
				fmt.Fprintf(conn, "VALUE %s\n", v)
			} else {
				fmt.Fprintln(conn, "NOT_FOUND")
			}

		case "DEL":
			// DEL key
			if len(parts) != 2 {
				fmt.Fprintln(conn, "ERR usage: DEL key")
				continue
			}
			key := parts[1]
			n := store.Del(key)
			fmt.Fprintf(conn, "DELETED %d\n", n)

		case "KEYS":
			keys := store.Keys()
			if len(keys) == 0 {
				fmt.Fprintln(conn, "KEYS")
			} else {
				fmt.Fprintf(conn, "KEYS %s\n", strings.Join(keys, " "))
			}

		case "STATS":
			fmt.Fprintf(conn, "GET %d SET %d DEL %d\n",
				atomic.LoadUint64(&store.totalGets),
				atomic.LoadUint64(&store.totalSets),
				atomic.LoadUint64(&store.totalDels),
			)

		case "QUIT":
			fmt.Fprintln(conn, "BYE")
			return

		default:
			fmt.Fprintln(conn, "ERR unknown command")
		}
	}

	if err := reader.Err(); err != nil {
		log.Printf("read error from %s: %v", conn.RemoteAddr(), err)
	}
}
