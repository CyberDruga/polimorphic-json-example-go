package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func panicIfErr(err any) {
	if err != nil {
		panic(err)
	}
}

type jsonData struct {
	Events []Event `json:"events"`
}

type Event struct {
	Item any
}

type genericEvent struct {
	Type string `json:"type"`
}

type Message struct {
	Text string `json:"text"`
}

type Joined struct {
	User string `json:"user"`
}

func (c *Event) UnmarshalJSON(text []byte) error {

	var t genericEvent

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

		switch event := event.Item.(type) {

		case Message:
			fmt.Println("Message: " + event.Text)

		case Joined:
			fmt.Printf("%s just joined\n", event.User)
		}

	}

}
