package greetings

import (
	"errors"
	"fmt"
	"math/rand/v2"
)

// Hello returns a greeting for the named person.
func Hello(name string) (message string, err error) {
	// If no name was given, return an error with a message.
	if name == "" {
		return message, errors.New("empty name")
	}

	// Create a message using a random format.
	message = fmt.Sprintf(randomFormat(), name)

	return message, nil
}

// Hellos returns a map that associates each of the named people
// with a greeting message.
func Hellos(names []string) (messages map[string]string, err error) {
	// A map to associate names with messages.s
	messages = make(map[string]string)

	// Loop through the received slice of names, calling
	// the `Hello` function to get a message for each name.
	for _, name := range names {
		var message string
		message, err = Hello(name)
		if err != nil {
			return nil, err
		}

		// In the map, assssociate the retrieved message with
		// the name.
		messages[name] = message
	}

	return messages, nil
}

// randomFormat returns one of a set of greeting messages. The returned
// message is selected at random.
func randomFormat() (messageFormat string) {
	// A slice of message formats.
	formats := []string{
		"Hi, %v. Welcome!",
		"Great to see you, %v!",
		"Hail, %v! Well met!",
		"Yo, %v.",
	}

	// Return a randomly selected message format by specifying
	// a random index for the slice of formats.
	messageFormat = formats[rand.IntN(len(formats))]

	return messageFormat
}
