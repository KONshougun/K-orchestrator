package orchestrator

import (
	"fmt"
	"io"
	"net"
)

func (o *Orchestrator) setConn(idx int) error {

	listener, err := net.Listen("tcp", ":18854")
	if err != nil {
		return err
	}
	defer listener.Close()

	conn, err := listener.Accept()
	if err != nil {
		return err
	}

	o.workerConns[idx] = conn
	fmt.Println("connessione col worker completata")
	return nil
}

func (o *Orchestrator) startWorkHandler(workersLen int) {
	for i := range workersLen {
		go o.setConn(i)
	}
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
