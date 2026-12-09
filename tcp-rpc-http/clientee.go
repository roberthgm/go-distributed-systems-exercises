package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"strings"
	"sync/atomic"
)

func main() {
	connAnterior, err := net.Dial("tcp", "10.60.200.16:8081")
	if err != nil {
		fmt.Println("Error conectando al anterior:", err)
		return
	}
	defer connAnterior.Close()
	fmt.Println("Conectado al anterior!")

	ln, err := net.Listen("tcp", ":8082")
	if err != nil {
		fmt.Println("Error abriendo servidor:", err)
		return
	}
	defer ln.Close()
	fmt.Println("Esperando al siguiente en :8082 (puedes chatear mientras)...")

	var connSiguiente atomic.Value

	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		fmt.Println("\nSiguiente conectado:", conn.RemoteAddr())
		connSiguiente.Store(conn)

		// Recibir del siguiente → mostrar y reenviar al anterior
		ss := bufio.NewScanner(conn)
		for ss.Scan() {
			t := ss.Text()
			fmt.Println("Siguiente:", t)
			fmt.Fprintln(connAnterior, t)
		}
	}()

	// Recibir del anterior → mostrar y reenviar al siguiente
	go func() {
		s := bufio.NewScanner(connAnterior)
		for s.Scan() {
			t := s.Text()
			fmt.Println("Anterior:", t)
			if v := connSiguiente.Load(); v != nil {
				if conn, ok := v.(net.Conn); ok {
					fmt.Fprintln(conn, t)
				}
			}
		}
	}()

	// Tu input
	s := bufio.NewScanner(os.Stdin)
	for fmt.Print("roberth: "); s.Scan(); fmt.Print("roberth: ") {
		t := strings.TrimSpace(s.Text())
		if t == "" {
			continue
		}
		mensaje := "roberth: " + t
		fmt.Fprintln(connAnterior, mensaje)
		if v := connSiguiente.Load(); v != nil {
			if conn, ok := v.(net.Conn); ok {
				fmt.Fprintln(conn, mensaje)
			}
		}
	}
}
