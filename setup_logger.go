package main

import (
	"log"
)

func SetupLogger() {
	log.SetFlags(log.Ldate | log.Ltime | log.Lshortfile)
}
