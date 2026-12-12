// A simple Bubble Tea program that runs both natively and in the browser via WASM.
package main

import (
	"log"

	"nimbleterminal.dev/booba"
	"nimbleterminal.dev/booba-example/internal/model"
)

func main() {
	if err := booba.Run(model.Model{}); err != nil {
		log.Fatal(err)
	}
}
