package orchestrator

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Orchestrator struct {
	pool        *pgxpool.Pool
	webServer   *http.Server
	dbConn      *pgx.Conn
	workerConns []net.Conn
}

func NewOrchestrator(workLen uint8) (*Orchestrator, error) {
	orche := &Orchestrator{
		//workLen: workLen,
	}
	var err error

	//DB CONN
	orche.pool, err = orche.initDbConn()
	if err != nil {
		return nil, err
	}
	fmt.Println("Pool creato")

	//HTTP CONN
	orche.webServer = orche.initWebServer()
	fmt.Println("Web server creato")

	//TCP CONN
	orche.workerConns, err = orche.initWorkConn(workLen)
	if err != nil {
		return nil, err
	}
	fmt.Println("WorkerConn creati")

	return orche, nil
}

func (o *Orchestrator) Start( /*ch chan error*/ ) {

	//Web server
	webCh := make(chan error)
	go o.startWebServer(webCh)

	//Workers
	workCh := make(chan error, 2)
	for i := range o.workerConns {
		go o.read(i, workCh)
	}

	for {
		//TODO in futuro andranno salvati in un log file
		select {
		case err := <-webCh:
			fmt.Println(err)

		case err := <-workCh:
			fmt.Println(err)
		}
	}

}

func (o *Orchestrator) Close() {
	o.webServer.Close()

	//CHECK background va bene??
	o.dbConn.Close(context.Background())

	for _, conn := range o.workerConns {
		conn.Close()
	}
}

func getEnvData(name string) (string, bool) {
	return os.LookupEnv(name)
}
