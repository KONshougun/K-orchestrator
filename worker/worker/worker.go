package worker

import (
	"errors"
	"fmt"
	"io"
	"net"
	"sync"
	"syscall"
	"time"
)

type Worker struct {
	conn net.Conn
	//Lo utilizzerò per controlare quante task sta svolgendo e
	//per la chiusura dell'infrastruttura
	w sync.WaitGroup
}

func NewWorker() (*Worker, error) {
	w := &Worker{}
	var err error

	for range 5 {
		w.conn, err = net.Dial("tcp", "localhost:18854")

		if err == nil {
			break
		}

		if errors.Is(err, syscall.ECONNREFUSED) {
			fmt.Println("Connection refused, retrying...")
			time.Sleep(2 * time.Second)
			continue
		}

		return nil, err
	}

	fmt.Println("connected")
	return w, nil
}

func (w *Worker) Start(ch chan error) {
	connCh := make(chan error)
	go w.read(connCh)

	for {
		if err := <-connCh; err != nil {
			//TODO in futuro salvarlo in un log
			fmt.Println(err)
			ch<-err
		}
	}
}

func (w *Worker) read(ch chan error) {
	buff := make([]byte, 10)
	for {
		_, err := io.ReadFull(w.conn, buff)
		if err != nil {
			ch <- err
			continue
		}

		//TODO elaborazione della task
	}
}
