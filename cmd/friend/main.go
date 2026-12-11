package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"strconv"
	"syscall"

	"minecraft-friend/internal/friend"
)

func env(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}

func limit(name string, fallback, minimum, maximum int) int {
	if value := os.Getenv(name); value != "" {
		n, err := strconv.Atoi(value)
		if err != nil || n < minimum || n > maximum {
			log.Fatalf("%s must be between %d and %d", name, minimum, maximum)
		}
		return n
	}
	return fallback
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	models := friend.NewModels(os.Getenv("OPENAI_API_KEY"), env("FRIEND_MODEL", "gpt-5.4-mini"), friend.Budget{
		Calls:        limit("FRIEND_CALLS_PER_HOUR", 90, 1, 600),
		HourlyTokens: limit("FRIEND_TOKENS_PER_HOUR", 180000, 10000, 2000000),
		OutputTokens: limit("FRIEND_OUTPUT_TOKENS", 800, 320, 2000),
		ContextBytes: limit("FRIEND_CONTEXT_BYTES", 5500, 3000, 12000),
	})
	if localModel := os.Getenv("FRIEND_OLLAMA_MODEL"); localModel != "" {
		models.SetOllama(env("FRIEND_OLLAMA_URL", "http://host.docker.internal:11434"), localModel)
	}
	controller := friend.Controller{
		World: &friend.World{
			Address:    env("FRIEND_RCON", "minecraft:25575"),
			Properties: env("FRIEND_PROPERTIES", "/minecraft/server.properties"),
		},
		Models:  models,
		Library: friend.Library{Dir: env("FRIEND_SCRIPTS", "/scripts")},
		Owner:   os.Getenv("FRIEND_OWNER"),
		Memory:  env("FRIEND_MEMORY", "/memory/mind.json"),
	}
	chats := make(chan friend.Chat, 16)
	log.Printf("MinecraftFriend cognition started, provider=%q.", models.Provider())
	go friend.WatchChat(ctx, env("FRIEND_CHAT_LOG", "/minecraft/logs/latest.log"), chats)
	controller.Serve(ctx, chats)
}
