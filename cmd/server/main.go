package main

import (
	"log"
	"pmap"
)

func main() {
	config := &pmap.ServerConfig{
		Key:       "helloworld",
		Port:      8808,
		LimitPort: make([]uint16, 0),
	}

	for i := 1; i <= 65535; i++ {
		config.LimitPort = append(config.LimitPort, uint16(i))
	}

	log.Printf("Starting server on port %d...", config.Port)
	log.Printf("Port range: %d-%d", config.LimitPort[0], config.LimitPort[len(config.LimitPort)-1])
	
	pmap.DoServer(config)
}
