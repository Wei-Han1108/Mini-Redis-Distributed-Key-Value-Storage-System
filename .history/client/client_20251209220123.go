package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
)

func main() {
	conn, err := net.Dial("tcp", "localhost:6380")
	if err != nil {
		panic(err)
	}
	defer conn.Close()

	reader := bufio.NewReader(os.Stdin)
	serverReader := bufio.NewScanner(conn)

	// 📌 读掉服务端的第一行欢迎语
	if serverReader.Scan() {
		fmt.Println(serverReader.Text())
	}

	for {
		fmt.Print("> ")
		line, _ := reader.ReadString('\n')
		fmt.Fprint(conn, line)

		if !serverReader.Scan() {
			fmt.Println("server closed")
			return
		}
		fmt.Println(serverReader.Text())
	}
}
