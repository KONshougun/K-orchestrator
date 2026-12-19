package main

import (
	"client/client"
	"log"
)

func main(){
	c, err := client.NewClient()
	if err!= nil{
		log.Fatal(err)
	}

	c.Start()
}