package main

import (
	"log"

	"github.com/aliffatulmf/zonaid/bootstrap"
)

func main() {
	if err := bootstrap.Start(); err != nil {
		log.Fatal(err)
	}
}
