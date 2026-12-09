package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
)

func main() {
	conn, err := net.Dial("tcp", "10.79.163.153:8082")
	if err != nil {
		fmt.Println("Error al conectar:", err)
		os.Exit(1)
	}
	defer conn.Close()

	// Pedir nombre
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Print("sideral")
	scanner.Scan()
	nombre := scanner.Text()

	// Enviar nombre al servidor como primer mensaje
	fmt.Fprintf(conn, "%s\n", nombre)
	fmt.Printf("✅ Conectado como [%s]\n", nombre)
	fmt.Println("──────────────────────────────────────────")
	fmt.Println("  COMANDOS DISPONIBLES:")
	fmt.Println("  votar            → Iniciar votación de líder")
	fmt.Println("  votar [nombre]   → Votar por alguien")
	fmt.Println("  salir            → Desconectarse")
	fmt.Println("──────────────────────────────────────────")

	// Goroutine para recibir mensajes del servidor
	go func() {
		s := bufio.NewScanner(conn)
		for s.Scan() {
			fmt.Println(s.Text())
		}
		fmt.Println("\n🔌 Desconectado del servidor.")
		os.Exit(0)
	}()

	// Enviar mensajes al servidor
	for scanner.Scan() {
		mensaje := scanner.Text()
		fmt.Fprintf(conn, "%s\n", mensaje)
		if mensaje == "salir" {
			fmt.Println("👋 Saliendo...")
			break
		}
	}
}