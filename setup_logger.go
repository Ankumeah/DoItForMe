package main

import (
	"io"
	"log"
	"os"
)

func SetupLogger() func() {
	file, err := os.OpenFile(
		"doitforme.log",
		os.O_CREATE|os.O_APPEND|os.O_WRONLY,
		0644,
	)
	if err != nil {
		log.Fatalf("Error creating log file: %v\n", err)
	}

	log.SetOutput(io.MultiWriter(os.Stdout, file))
	log.SetFlags(log.Ldate | log.Ltime | log.Lshortfile)

	return func() { file.Close() }
}
