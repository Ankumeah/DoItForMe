package main

import (
	"log"

	"github.com/Ankumeah/DoItForMe/state"
)

func main() {
	log.Println("Setting up logger")
	closeLogFile := SetupLogger()
	defer closeLogFile()

	log.Println("Loading env")
	LoadEnv()

	log.Println("Getting slack conn")
	GetConn()

	log.Println("Setup done!")

	go state.Conn.Client.Run() // TODO: Handle error
	HandleMessages()
}
