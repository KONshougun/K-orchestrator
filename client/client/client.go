package client

import (
	"fmt"
	"io"
	"net/http"
)

type Client struct {
}

const URL = "http://localhost:8080/"

func NewClient() (*Client, error) {
	var c *Client

	return c, nil
}

func (c *Client) Start() {
	//TODO in futuro generare richieste randomiche
	c.sayHello()
}

func (c *Client) sayHello() {
	url := URL+"daje"

	resp, err := http.Get(url)
	if err != nil {
		fmt.Println("Connection error:", err)
		return
	}

	defer resp.Body.Close()

	// Legge la risposta
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Println("Read error:", err)
		return
	}

	fmt.Println("Status:", resp.Status)
	fmt.Println("Response:", string(body))
}
