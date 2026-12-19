package main

import (
	"fmt"
	"log"
	"worker/worker"
)

func main() {

	workers := make([]*worker.Worker, 2)
	ch := make([]chan error, 2)

	for i, w := range workers {
		var err error
		w, err = worker.NewWorker()
		if err != nil {
			log.Fatal(err)
		}

		go w.Start(ch[i])
	}
	for {
		//TODO in futuro andranno salvati in un log file
		select {
		case err := <-ch[0]:
			fmt.Println(err)

		case err := <-ch[1]:
			fmt.Println(err)
		}
	}
}
