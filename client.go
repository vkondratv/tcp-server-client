package main
import (
	"fmt"
	"net"
	"bufio"
)

func main() {
	conn, err := net.Dial("tcp", "localhost:8080")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer conn.Close()

	reader := bufio.NewReader(conn)

	got, err := reader.ReadString('\n')
	if err != nil {
		fmt.Println(err)
		return
	}

	//got = strings.TrimSpace(got)

	if got != "OK\n" {
		fmt.Println(err)
		return
	}
}