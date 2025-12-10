package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"strings"
	"sync"
	"sync/atomic"
)

// Store 是线程安全的 KV 存储
type entry struct {
	key   string
	value string
	state uint8 // 0=empty, 1=occupied, 2=tombstone
}

const (
	empty     = 0
	occupied  = 1
	tombstone = 2
)

type Store struct {
	mu        sync.RWMutex
	table     []entry
	size      int
	totalGets uint64
	totalSets uint64
	totalDels uint64
}

func NewStore() *Store {
	return &Store{
		table: make([]entry, 1024), // 初始大小可调
	}
}

func hashString(s string) uint64 {
	h := uint64(1469598103934665603)
	const prime64 = 1099511628211
	for i := 0; i < len(s); i++ {
		h ^= uint64(s[i])
		h *= prime64
	}
	return h
}

func (s *Store) findSlot(key string) (int, bool) {
	n := len(s.table)
	h := hashString(key) % uint64(n)
	idx := int(h)

	for i := 0; i < n; i++ {
		pos := (idx + i) % n
		e := &s.table[pos]

		if e.state == empty {
			return pos, false
		}
		if e.state == occupied && e.key == key {
			return pos, true
		}
		// tombstone: keep searching
	}
	return -1, false
}

func (s *Store) Get(key string) (string, bool) {
	atomic.AddUint64(&s.totalGets, 1)
	s.mu.RLock()
	defer s.mu.RUnlock()

	idx, found := s.findSlot(key)
	if !found {
		return "", false
	}
	return s.table[idx].value, true
}

func (s *Store) resize() {
	old := s.table
	newSize := len(old) * 2
	if newSize == 0 {
		newSize = 1024
	}
	newTable := make([]entry, newSize)

	// 重新插入所有 occupied 的 entry 到 newTable（开地址 + 线性探测）
	for _, e := range old {
		if e.state != occupied {
			continue
		}
		h := hashString(e.key) % uint64(newSize)
		idx := int(h)
		for i := 0; i < newSize; i++ {
			pos := (idx + i) % newSize
			if newTable[pos].state == empty {
				newTable[pos] = entry{
					key:   e.key,
					value: e.value,
					state: occupied,
				}
				break
			}
		}
	}

	s.table = newTable
	// size 不变，仍是已占用元素数量
	// tombstone 在这里被彻底清理掉了
}

func (s *Store) Set(key, value string) {
	atomic.AddUint64(&s.totalSets, 1)
	s.mu.Lock()
	defer s.mu.Unlock()

	// 注意：这里已经拿了锁，所以 resize() 内部不能再调用 Set / 再加锁
	if float64(s.size)/float64(len(s.table)) > 0.7 {
		s.resize()
	}

	idx, found := s.findSlot(key)
	if idx == -1 {
		return
	}
	if !found {
		s.size++
	}
	s.table[idx] = entry{key: key, value: value, state: occupied}
}

func (s *Store) Del(key string) int {
	atomic.AddUint64(&s.totalDels, 1)
	s.mu.Lock()
	defer s.mu.Unlock()

	idx, found := s.findSlot(key)
	if !found {
		return 0
	}

	s.table[idx].state = tombstone
	s.size--
	return 1
}

func (s *Store) Keys() []string {
	s.mu.RLock()
	defer s.mu.RUnlock()

	keys := make([]string, 0, s.size)

	for i := range s.table {
		e := &s.table[i]
		if e.state == occupied {
			keys = append(keys, e.key)
		}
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
