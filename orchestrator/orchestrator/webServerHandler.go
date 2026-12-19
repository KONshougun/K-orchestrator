package orchestrator

import (
	"encoding/json"
	"net/http"
)

func (o *Orchestrator) initWebServer() *http.Server {
	mux := http.NewServeMux()

	//TODO handlers e requests
	mux.HandleFunc("POST /tasks", o.createTask)
	mux.HandleFunc("GET /tasks", o.getTasks)
	mux.HandleFunc("GET /tasks/{id}", o.getTask)
	mux.HandleFunc("/daje", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Hello world!"))
	})

	return &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}
}
func (o *Orchestrator) startWebServer(ch chan error) {
	if err := o.webServer.ListenAndServe(); err != nil &&
		err != http.ErrServerClosed {
		ch <- err
	}
}
func (o *Orchestrator) createTask(w http.ResponseWriter, r *http.Request) {
	
	err := json.NewDecoder(r.Body).Decode(&task)

}

func (o *Orchestrator) getTasks(w http.ResponseWriter, r *http.Request) {

}
func (o *Orchestrator) getTask(w http.ResponseWriter, r *http.Request) {

}
