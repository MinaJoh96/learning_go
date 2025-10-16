package greetings

import (
				"fmt"
				"errors"
				"math/rand"
)

func Hello(name string) (string, error) {
	//If no name was given, return an error with a message.
	if name == "" {
		return "", errors.New("No name was give")
	}
	message := fmt.Sprintf(randomFormat(), name)
	return message, nil;
}

func randomFormat() string {

	formats := []string {
		"Hallaisikken, %v!",
		"Great to see you, %v!",
		"Hail, %v! Well met!",
	}

	return formats[rand.Intn(len(formats))]
}
