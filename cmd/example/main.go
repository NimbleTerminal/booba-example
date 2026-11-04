// A simple BubbleTea program that runs both natively and in the browser via WASM.
package main

import (
	"log"

	booba "nimbleterminal.dev/booba"
	"nimbleterminal.dev/booba-example/internal/model"
)

func main() {
	if err := booba.Run(model.InitialModel()); err != nil {
		log.Fatal(err)
	}
}
