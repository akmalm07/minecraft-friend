package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"minecraft-friend/internal/provisioning"
)

func main() {
	port := flag.Int("port", provisioning.DefaultPort, "local Minecraft server port")
	acceptEULA := flag.Bool("accept-eula", false, "confirm acceptance of https://aka.ms/MinecraftEULA")
	stop := flag.Bool("stop", false, "stop the hosted Minecraft server and save the world")
	flag.Parse()

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	if err := run(ctx, *port, *acceptEULA, *stop); err != nil && ctx.Err() == nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context, port int, acceptEULA, stop bool) error {
	if port < 1 || port > 65535 {
		return fmt.Errorf("port must be between 1 and 65535")
	}
	root, err := os.Getwd()
	if err != nil {
		return err
	}
	server := provisioning.Server{Root: root, Port: port}
	if stop {
		return server.Stop(ctx)
	}
	if !acceptEULA {
		return fmt.Errorf("read https://aka.ms/MinecraftEULA and pass -accept-eula to start a server if you accept")
	}
	if err := server.Start(ctx); err != nil {
		return err
	}
	log.Printf("Minecraft is ready at 127.0.0.1:%d", port)
	return nil
}
