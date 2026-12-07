package main

import (
	"encoding/json"
	"fmt"
	"os"
)

// INFO: yes, I'm lazy
func panicIfErr(err any) {
	if err != nil {
		panic(err)
	}
}

type jsonData struct {
	Events []Event `json:"events"`
}

// INFO: Interfaces or Any cannot have a function, so the workaround is to have a struct with an any inside
type Event struct {
	Item any
}

// INFO: This is used just to detect the type, since in this case all possible objects has a "type" key
type genericEvent struct {
	Type string `json:"type"`
}

type Message struct {
	Text string `json:"text"`
}

type Joined struct {
	User string `json:"user"`
}

// INFO: Each type can tell json unmarshler how it wants to be unmarshalled
// see `json.Unmarshler` for more info
func (c *Event) UnmarshalJSON(text []byte) error {

	var t genericEvent

	// INFO: in this case `text` is just a small part of the json:
	// ex.: `{ "type": "message", "text": "this is some text" }`
	// so constantly unmarshaling it shouldn't be a problem.
	// I just want the type in here for the switch later
	err := json.Unmarshal(text, &t)
	panicIfErr(err)

	switch t.Type {

	case "message":
		var message Message
		err := json.Unmarshal(text, &message)
		panicIfErr(err)
		c.Item = message

	case "joined":
		var joined Joined
		err := json.Unmarshal(text, &joined)
		panicIfErr(err)
		c.Item = joined

	default:
		panic("no type found")

	}

	return nil
}

func main() {

	var data, err = os.ReadFile("input.json")
	panicIfErr(err)

	var jsonData jsonData

	json.Unmarshal(data, &jsonData)

	for _, event := range jsonData.Events {

		// INFO: In here I can just switch with the item type,
		// while also already converting `event` into the correct type as well
		switch event := event.Item.(type) {

		case Message:
			fmt.Println("Message: " + event.Text)

		case Joined:
			fmt.Printf("%s just joined\n", event.User)

		default:
			fmt.Printf("not sure what type this is")
		}

	}

}
