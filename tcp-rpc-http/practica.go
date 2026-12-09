package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"strings"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "Uso: server | client <ip:puerto>")
		os.Exit(1)
	}

	var conn net.Conn
	var err error

	if os.Args[1] == "server" {
		ln, err := net.Listen("tcp", ":8082")
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		defer ln.Close()
		fmt.Println("Esperando conexión en :8082 ...")
		conn, err = ln.Accept()
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println("Conectado:", conn.RemoteAddr())
	} else if os.Args[1] == "client" {
		if len(os.Args) < 3 {
			fmt.Fprintln(os.Stderr, "Uso: client <ip:puerto>")
			os.Exit(1)
		}
		conn, err = net.Dial("tcp", os.Args[2])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println("Conectado a", os.Args[2])
	} else {
		fmt.Fprintln(os.Stderr, "Modo desconocido:", os.Args[1])
		fmt.Fprintln(os.Stderr, "Uso: server | client <ip:puerto>")
		os.Exit(1)
	}
	defer conn.Close()

	done := make(chan struct{})
	go func() {
		defer close(done)
		s := bufio.NewScanner(conn)
		for s.Scan() {
			fmt.Println("Remoto:", s.Text())
		}
	}()

	s := bufio.NewScanner(os.Stdin)
	for fmt.Print("Tú: "); s.Scan(); fmt.Print("Tú: ") {
		if t := strings.TrimSpace(s.Text()); t != "" {
			fmt.Fprintln(conn, t)
		}
	}
	<-done
}
