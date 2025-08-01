package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"net"
)

type Cliente chan<- string

var (
	clientesEntrantes = make(chan Cliente)
	clientesSalientes = make(chan Cliente)
	mensajes          = make(chan string)

	host   = flag.String("h", "localhost", "host")
	puerto = flag.Int("p", 3090, "puerto")
)

//cliente -> server -> handleconnection

func HandleConnection(conn net.Conn) {
	defer conn.Close()
	mensaje := make(chan string)
	go EscritorMensajes(conn, mensaje)

	clientName := conn.RemoteAddr().String()
	mensaje <- fmt.Sprintf("bienvenido al server, tu nombre es: %s\n", clientName)
	mensajes <- fmt.Sprintf("Nuevo cliente aquí, nombre %s\n", clientName)
	clientesEntrantes <- mensaje
	inputMenssage := bufio.NewScanner(conn)
	for inputMenssage.Scan() {
		mensajes <- fmt.Sprintf("%s: %s\n", clientName, inputMenssage.Text())
	}

	clientesSalientes <- mensajes
	mensajes <- fmt.Sprintf("%s dice adiós", clientName)
}

func EscritorMensajes(conn net.Conn, mensajes <-chan string) {
	for mensaje := range mensajes {
		fmt.Fprintln(conn, mensaje)
	}
}

func Broadcast() {
	clientes := make(map[Cliente]bool)
	for {
		select {
		case mensaje := <-mensajes:
			for cliente := range clientes {
				cliente <- mensaje
			}
		case nuevoCliente := <-clientesEntrantes:
			clientes[nuevoCliente] = true

		case clienteSaliendo := <-clientesSalientes:
			delete(clientes, clienteSaliendo)
			close(clienteSaliendo)
		}
	}
}

func main() {
	listener, err := net.Listen("tcp", fmt.Sprintf("%s:%d", *host, *puerto))

	if err != nil {
		log.Fatal(err)
	}
	go Broadcast()
	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Print(err)
			continue
		}
		go HandleConnection(conn)
	}
}
