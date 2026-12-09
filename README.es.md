# Ejercicios de sistemas distribuidos en Go

Comunicación entre procesos con la biblioteca estándar de Go:

| Archivo | Tema |
|---|---|
| `servidor.go`, `cliente.go`, `clientee.go` | Sockets TCP cliente-servidor |
| `servidor_tcp_chat.go` | Servidor TCP de chat |
| `servidor_rpc.go` | RPC (`net/rpc`) |
| `sercr_http.go`, `servidor_usuarios.go` | Servidores HTTP |
| `ejer*.go`, `eje4.go`, `practica.go` | Ejercicios de goroutines, canales y concurrencia |

```bash
go run tcp-rpc-http/servidor.go
```
