package main

import (
	"log"
	"time"

	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/worker"
)

func main() {
	// Configure gRPC keepalive to prevent silent connection drops
	c, err := client.Dial(client.Options{
		HostPort: client.DefaultHostPort,
		KeepAlive: &client.KeepAliveConfig{
			Time:    30 * time.Second,
			Timeout: 10 * time.Second,
		},
	})
	if err != nil {
		log.Fatalln("Unable to create client", err)
	}
	defer c.Close()

	w := worker.New(c, "default-task-queue", worker.Options{
		// Ensure sticky execution falls back gracefully
		StickyScheduleToStartTimeout: 5 * time.Second,
	})

	log.Println("Worker started successfully")
	if err := w.Run(worker.InterruptCh()); err != nil {
		log.Fatalln("Unable to start worker", err)
	}
}