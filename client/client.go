package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
)

func run() error {
	conn, err := net.Dial("tcp", "localhost:8080")
	if err != nil {
		return fmt.Errorf("Не удалось подключиться: %w", err)
	}
	defer conn.Close()

	reader := bufio.NewReader(conn)
	got, err := reader.ReadString('\n')
	if err != nil {
		return fmt.Errorf("Ошибка чтения: %w", err)
	}

	if got != "OK\n" {
		return fmt.Errorf("Ожидалось OK\\n, получено %q", got)
	}

	fmt.Println("Ответ совпал:", got)
	return nil
}
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "Ошибка: ", err)
		os.Exit(1)
	}
}
