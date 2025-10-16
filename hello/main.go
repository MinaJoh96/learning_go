package main

import (
	"fmt"
	"log"
	"rsc.io/quote"

	"example.com/greetings"
)

func main() {
	log.SetPrefix("greetings: ")
	log.SetFlags(0) // flag to disable printing - den viser tidspunkt for erroren

	message, err := greetings.Hello("Mina")

	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(message)

	fmt.Println("Remember: ", quote.Opt())
}
