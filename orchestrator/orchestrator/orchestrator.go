package orchestrator

import (
	"fmt"
	"net"
	"net/http"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Orchestrator struct {
	pool        *pgxpool.Pool
	webServer   *http.Server
	workerConns []net.Conn
}

func NewOrchestrator() (*Orchestrator, error) {
	orche := &Orchestrator{}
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
	/*orche.workerConns, err = orche.initWorkConn(workLen)
	if err != nil {
		return nil, err
	}
	fmt.Println("WorkerConn creati")*/

	return orche, nil
}

func (o *Orchestrator) Start(workLen int) {

	//Web server
	go o.startWebServer()
	go o.startWorkHandler(workLen)

}

func (o *Orchestrator) Close() {
	o.webServer.Close()

	//CHECK background va bene??
	o.pool.Close()

	for _, conn := range o.workerConns {
		conn.Close()
	}
}

func getEnvData(name string) (string, bool) {
	return os.LookupEnv(name)
}
