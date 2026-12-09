package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"strings"
	"time"
)

var serverAddr = "10.240.56.138:8082"

func conectar() net.Conn {
	for {
		conn, err := net.Dial("tcp", serverAddr)
		if err == nil {
			return conn
		}
		fmt.Println("Reconectando en 3s...")
		time.Sleep(3 * time.Second)
	}
}

func ayuda() {
	fmt.Println("Comandos disponibles:")
	fmt.Println("  /vote <nombre>  → proponer nuevo servidor")
	fmt.Println("  /si             → votar a favor")
	fmt.Println("  /no             → votar en contra")
	fmt.Println("  /salir          → desconectarse")
	fmt.Println("  /ayuda          → mostrar comandos")
}

func main() {
	conn := conectar()
	fmt.Println("Conectado! Escribe /ayuda para ver comandos")

	// Recibir mensajes
	go func() {
		s := bufio.NewScanner(conn)
		for s.Scan() {
			t := s.Text()
			fmt.Println(t)
			if strings.Contains(t, "nuevo servidor") {
				fmt.Println("Reconectando al nuevo servidor en 3s...")
				time.Sleep(3 * time.Second)
				conn = conectar()
				go func(c net.Conn) {
					ns := bufio.NewScanner(c)
					for ns.Scan() {
						fmt.Println(ns.Text())
					}
				}(conn)
			}
		}
		fmt.Println("Servidor desconectado, reconectando...")
		conn = conectar()
	}()

	s := bufio.NewScanner(os.Stdin)
	for fmt.Print(""); s.Scan(); fmt.Print("") {
		t := strings.TrimSpace(s.Text())
		if t == "" {
			continue
		}

		switch {
		case t == "/ayuda":
			ayuda()
		case t == "/salir":
			fmt.Println("Saliendo...")
			conn.Close()
			os.Exit(0)
		case t == "/si":
			fmt.Fprintln(conn, "si")
		case t == "/no":
			fmt.Fprintln(conn, "no")
		case strings.HasPrefix(t, "/vote "):
			candidato := strings.TrimPrefix(t, "/vote ")
			fmt.Fprintln(conn, "vote "+candidato)
		default:
			// Mensaje normal
			fmt.Fprintln(conn, t)
		}
	}
}
