package main

import (
	"fmt"
	"net"
	"os"
)

func run() error {
	listener, err := net.Listen("tcp", ":8080")
	if err != nil {
		return fmt.Errorf("Не удалось занять порт 8080: %w", err)
	}
	defer listener.Close()

	message := "OK\n"
	for {
		conn, err := listener.Accept()
		if err != nil {
			return fmt.Errorf("Ошибка при принятии соединения: %w", err)
		}

		if _, err := conn.Write([]byte(message)); err != nil {
			fmt.Fprintf(os.Stderr, "Ошибка отправки клиенту %v: %v\n", conn.RemoteAddr(), err)
		}
		conn.Close()
	}
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "Ошибка: ", err)
		os.Exit(1)
	}
}
