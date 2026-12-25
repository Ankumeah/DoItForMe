package main

import (
	"log"
)

func main() {
	log.Println("Loading env")
	LoadEnv()

	log.Println("Getting slack conn")
	GetConn()

	log.Println("Setup done!")

	go Conn.Client.Run() // TODO: Handle error
	HandleMessages()
}
