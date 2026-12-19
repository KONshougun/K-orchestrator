package orchestrator

import (
	"fmt"
	"io"
	"net"
)

func (o *Orchestrator) initWorkConn(workLen uint8) ([]net.Conn, error) {

	conns := make([]net.Conn, workLen)

	listener, err := net.Listen("tcp", ":18854")
	if err != nil {
		return nil, err
	}
	for i := range workLen {
		conns[i], err = listener.Accept()
		if err != nil {
			return nil, err
		}
	}

	fmt.Println("connessioni coi worker completate")
	return conns, nil
}

func (o *Orchestrator) read(i int, ch chan error) {
	buff := make([]byte, 10)
	for {
		//Leggo l'header
		_, err := io.ReadFull(o.workerConns[i], buff)
		if err != nil {
			ch <- err
		}
	}
}
