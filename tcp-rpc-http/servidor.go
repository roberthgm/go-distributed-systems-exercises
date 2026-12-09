package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"strings"
	"sync"
	"time"
)

var (
	clients = map[net.Conn]string{}
	mu      sync.Mutex
	votes   = map[string]int{}
	voteMu  sync.Mutex
	voting  bool
)

func broadcast(msg string, exclude net.Conn) {
	mu.Lock()
	defer mu.Unlock()
	for c := range clients {
		if c != exclude {
			fmt.Fprintln(c, msg)
		}
	}
}

func handleClient(conn net.Conn) {
	defer conn.Close()

	fmt.Fprint(conn, "Tu nombre: ")
	s := bufio.NewScanner(conn)
	if !s.Scan() {
		return
	}
	name := strings.TrimSpace(s.Text())

	mu.Lock()
	clients[conn] = name
	mu.Unlock()

	fmt.Println(name, "conectado desde", conn.RemoteAddr())
	broadcast("*** "+name+" entró ***", conn)

	defer func() {
		mu.Lock()
		delete(clients, conn)
		mu.Unlock()
		broadcast("*** "+name+" salió ***", nil)
	}()

	for s.Scan() {
		t := strings.TrimSpace(s.Text())
		if t == "" {
			continue
		}
		if strings.HasPrefix(t, "vote ") {
			candidato := strings.TrimPrefix(t, "vote ")
			go iniciarVotacion(candidato)
			continue
		}
		if t == "si" || t == "no" {
			voteMu.Lock()
			if voting {
				votes[t]++
			}
			voteMu.Unlock()
			continue
		}
		msg := name + ": " + t
		fmt.Println(msg)
		broadcast(msg, conn)
	}
}

func iniciarVotacion(candidato string) {
	voteMu.Lock()
	if voting {
		voteMu.Unlock()
		return
	}
	voting = true
	votes = map[string]int{}
	voteMu.Unlock()

	broadcast("*** VOTACION: proponen a "+candidato+" como nuevo servidor. Escribe /si o /no en 10s ***", nil)
	fmt.Println("*** VOTACION iniciada para:", candidato, "***")

	ticker := time.NewTicker(1 * time.Second)
	timeout := time.After(10 * time.Second)
	go func() {
		for {
			select {
			case <-ticker.C:
				voteMu.Lock()
				si := votes["si"]
				no := votes["no"]
				voteMu.Unlock()
				broadcast(fmt.Sprintf("[ Votos: SI=%d | NO=%d ]", si, no), nil)
				fmt.Printf("[ Votos: SI=%d | NO=%d ]\n", si, no)
			case <-timeout:
				ticker.Stop()
				return
			}
		}
	}()

	time.Sleep(10 * time.Second)

	voteMu.Lock()
	si := votes["si"]
	no := votes["no"]
	voting = false
	voteMu.Unlock()

	if si > no {
		broadcast("*** "+candidato+" es el nuevo servidor! Reconectense a su IP:8082 ***", nil)
		fmt.Println("=====================================")
		fmt.Println("NUEVO SERVIDOR ELEGIDO:", candidato)
		fmt.Println("Este servidor se cerrará en 2s...")
		fmt.Println("=====================================")
		time.Sleep(2 * time.Second)
		os.Exit(0)
	} else {
		broadcast("*** Votacion rechazada ("+fmt.Sprintf("%d si, %d no", si, no)+") ***", nil)
		fmt.Println("*** Votacion rechazada:", si, "si,", no, "no ***")
	}
}

func serverInput(nombre string) {
	s := bufio.NewScanner(os.Stdin)
	for fmt.Print(""); s.Scan(); fmt.Print("") {
		t := strings.TrimSpace(s.Text())
		if t == "" {
			continue
		}
		switch {
		case t == "/ayuda":
			fmt.Println("Comandos:")
			fmt.Println("  /vote <nombre>  → iniciar votación")
			fmt.Println("  /si             → votar a favor")
			fmt.Println("  /no             → votar en contra")
			fmt.Println("  /ayuda          → mostrar comandos")
		case strings.HasPrefix(t, "/vote "):
			candidato := strings.TrimPrefix(t, "/vote ")
			go iniciarVotacion(candidato)
		case t == "/si":
			voteMu.Lock()
			if voting {
				votes["si"]++
			}
			voteMu.Unlock()
		case t == "/no":
			voteMu.Lock()
			if voting {
				votes["no"]++
			}
			voteMu.Unlock()
		default:
			msg := nombre + ": " + t
			fmt.Println(msg)
			broadcast(msg, nil)
		}
	}
}

func main() {
	fmt.Print("Tu nombre: ")
	r := bufio.NewReader(os.Stdin)
	nombreServidor, _ := r.ReadString('\n')
	nombreServidor = strings.TrimSpace(nombreServidor)

	ln, err := net.Listen("tcp", ":8082")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer ln.Close()
	fmt.Println("Servidor activo en 10.240.56.181:8082")
	fmt.Println("Bienvenido", nombreServidor, "- escribe /ayuda para comandos")

	go serverInput(nombreServidor)

	for {
		conn, err := ln.Accept()
		if err != nil {
			continue
		}
		go handleClient(conn)
	}
}
