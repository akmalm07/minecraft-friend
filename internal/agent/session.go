package agent

import (
	"crypto/subtle"
	"errors"
	"io"
	"log"
	"strings"
	"sync"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"minecraft-friend/internal/adapterpb"
)

// Session translates player requests into typed actions for one adapter.
type Session struct {
	adapterpb.UnimplementedMinecraftAdapterServer

	Token       string
	Owner       string
	JoinAddress string
	connection  sync.Mutex
}

func (s *Session) Connect(stream adapterpb.MinecraftAdapter_ConnectServer) error {
	md, _ := metadata.FromIncomingContext(stream.Context())
	token := md.Get("adapter-token")
	if len(token) != 1 || subtle.ConstantTimeCompare([]byte(token[0]), []byte(s.Token)) != 1 {
		return status.Error(codes.Unauthenticated, "invalid adapter token")
	}
	if !s.connection.TryLock() {
		return status.Error(codes.AlreadyExists, "adapter already connected")
	}
	defer s.connection.Unlock()

	ready := false
	for {
		event, err := stream.Recv()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}

		switch payload := event.GetEvent().(type) {
		case *adapterpb.BotEvent_Ready:
			ready = true
			log.Printf("%s joined Minecraft Java %s. Player address: %s", payload.Ready.GetUsername(), payload.Ready.GetVersion(), s.JoinAddress)
		case *adapterpb.BotEvent_Disconnected:
			ready = false
			log.Printf("Bot disconnected: %q. Reconnecting.", payload.Disconnected.GetReason())
		case *adapterpb.BotEvent_Chat:
			if !ready || (s.Owner != "" && !strings.EqualFold(payload.Chat.GetPlayer(), s.Owner)) {
				continue
			}
			action := command(payload.Chat)
			if action == nil {
				continue
			}
			if err := stream.Send(action); err != nil {
				return err
			}
		}
	}
}

func command(chat *adapterpb.Chat) *adapterpb.Action {
	words := strings.Fields(strings.ToLower(chat.GetMessage()))
	if len(words) == 0 || words[0] != "friend" {
		return nil
	}

	kind := adapterpb.Action_HELP
	switch strings.Join(words[1:], " ") {
	case "follow", "follow me":
		kind = adapterpb.Action_FOLLOW
	case "stop", "wait here":
		kind = adapterpb.Action_STOP
	case "jump", "jump up":
		kind = adapterpb.Action_JUMP
	case "status", "how are you", "how are you?":
		kind = adapterpb.Action_STATUS
	}
	return &adapterpb.Action{Kind: kind, Player: chat.GetPlayer()}
}
