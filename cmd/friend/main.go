package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"minecraft-friend/internal/friend"
)

func env(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	model := env("FRIEND_MODEL", "gpt-5.4-mini")
	typeSafeKey := env("TYPESAFE_API_KEY", os.Getenv("TYPESAFEAI_API_KEY"))
	models := friend.NewModels(os.Getenv("OPENAI_API_KEY"), model, env("FRIEND_STRATEGIST_MODEL", model),
		typeSafeKey, os.Getenv("OPENROUTER_API_KEY"))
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
	}
	chats := make(chan friend.Chat, 16)
	log.Printf("MinecraftFriend is listening for game chat. Jev configured=%t; %s.", typeSafeKey != "" || os.Getenv("OPENROUTER_API_KEY") != "", models.Provider())
	go friend.WatchChat(ctx, env("FRIEND_CHAT_LOG", "/minecraft/logs/latest.log"), chats)
	controller.Serve(ctx, chats)
}
