package main

import (
	"fmt"
	"log"
	"time"

	"github.com/simoouahbiGHALINOA/eco-service-discovery-engine/internal/registry"
)

func main() {
	now := time.Now()
	services := registry.New()
	if err := services.Register("catalog", "127.0.0.1:8080", time.Minute, now); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("catalog endpoints: %v\n", services.Resolve("catalog", now))
}
