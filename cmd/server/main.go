package main

import (
	"context"
	"crypto/rand"
	"flag"
	"fmt"
	"log"
	"net"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"regexp"
	"strconv"
	"syscall"

	"google.golang.org/grpc"
	"minecraft-friend/internal/adapterpb"
	"minecraft-friend/internal/agent"
	"minecraft-friend/internal/provisioning"
)

var playerName = regexp.MustCompile(`^[A-Za-z0-9_]{3,16}$`)

func main() {
	port := flag.Int("port", 25565, "local Minecraft server port")
	host := flag.String("host", "127.0.0.1", "server hostname for join-only mode")
	playerAddress := flag.String("player-address", "", "player-facing address if it differs from the bot address")
	bot := flag.String("bot", "MinecraftFriend", "bot's in-game username")
	owner := flag.String("owner", "", "restrict bot commands to this Minecraft username")
	acceptEULA := flag.Bool("accept-eula", false, "confirm acceptance of https://aka.ms/MinecraftEULA")
	joinOnly := flag.Bool("join-only", false, "join an existing offline-mode server on this PC")
	stop := flag.Bool("stop", false, "stop the hosted Minecraft server and save the world")
	flag.Parse()

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	if err := run(ctx, *port, *host, *playerAddress, *bot, *owner, *acceptEULA, *joinOnly, *stop); err != nil && ctx.Err() == nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context, port int, host, playerAddress, bot, owner string, acceptEULA, joinOnly, stop bool) error {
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
	if !joinOnly && !acceptEULA {
		return fmt.Errorf("read https://aka.ms/MinecraftEULA and pass -accept-eula to start a server if you accept")
	}
	if !playerName.MatchString(bot) || (owner != "" && !playerName.MatchString(owner)) {
		return fmt.Errorf("bot and owner names must be 3–16 letters, digits, or underscores")
	}
	entry := filepath.Join(root, "adapters", "mineflayer", "dist", "index.js")
	if _, err := os.Stat(entry); err != nil {
		return fmt.Errorf("run from the repository root after building the Mineflayer adapter: %w", err)
	}
	node, err := exec.LookPath("node")
	if err != nil {
		return fmt.Errorf("find Node.js: %w", err)
	}
	if !joinOnly {
		host = "127.0.0.1"
		log.Print("Starting the persistent Paper server. First startup downloads Paper and generates the world.")
		if err := server.Start(ctx); err != nil {
			return err
		}
	}

	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return err
	}
	defer listener.Close()
	if playerAddress == "" {
		playerAddress = net.JoinHostPort(host, strconv.Itoa(port))
	}
	token := rand.Text()
	rpc := grpc.NewServer(grpc.MaxRecvMsgSize(4096))
	adapterpb.RegisterMinecraftAdapterServer(rpc, &agent.Session{Token: token, Owner: owner, JoinAddress: playerAddress})
	defer rpc.Stop()
	go func() {
		if err := rpc.Serve(listener); err != nil {
			log.Printf("Adapter service: %v", err)
		}
	}()

	command := exec.CommandContext(ctx, node, entry)
	command.Env = append(os.Environ(),
		"FRIEND_RPC_ADDRESS="+listener.Addr().String(),
		"FRIEND_RPC_TOKEN="+token,
		"FRIEND_MC_HOST="+host,
		"FRIEND_MC_PORT="+strconv.Itoa(port),
		"FRIEND_MC_VERSION="+provisioning.Version,
		"FRIEND_MC_BOT="+bot,
	)
	command.Stdout, command.Stderr = os.Stdout, os.Stderr
	if err := command.Run(); err != nil {
		return fmt.Errorf("Mineflayer adapter exited: %w", err)
	}
	return nil
}
