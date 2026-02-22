package main

import (
	"fmt"
	"log"

	"github.com/olivierjm/vitals/internal/hello"
)

func main() {
	// fmt.Println("Vitals agent -- starting ...")
	msg, err := hello.Greet("Olivier")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(msg)
}
