package main

import (
	"fmt"
	"log"
	"os"
	"reflect"
)

func LoadEnv() {
	t := reflect.TypeOf(Env)
	v := reflect.ValueOf(&Env).Elem()

	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		envName, ok := field.Tag.Lookup("env")
		if !ok {
			log.Fatalf("Error: env name for %s unset. Exiting\n", field.Name)
		}
		envValue, ok := os.LookupEnv(envName)
		if !ok {
			log.Fatalf("Error: env var %s unset. Exiting\n", envName)
		}

		v.Field(i).SetString(envValue)
	}

	fmt.Println(Env)
}
