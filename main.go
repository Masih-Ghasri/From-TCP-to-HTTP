package main

import (
	"fmt"
	"log"
	"os"
)

func main() {
	Open, err := os.Open("messages.txt")
	if err != nil {
		log.Fatal(err)
	}

	for {
		data := make([]byte, 8)
		n, err := Open.Read(data)
		if err != nil {
			break
		}
		fmt.Printf("read: %s\n", string(data[:n]))
	}
}
