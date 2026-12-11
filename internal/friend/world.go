package friend

import (
	"bufio"
	"context"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"

	"io"
	"net"
	"os"
	"regexp"
	"strings"
	"sync"
	"time"
)

type World struct {
	Address, Properties string
	mu                  sync.Mutex
	conn                net.Conn
}

func (w *World) command(ctx context.Context, command string) (string, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return "", err
	}
	deadline := time.Now().Add(3 * time.Second)
	if until, ok := ctx.Deadline(); ok && until.Before(deadline) {
		deadline = until
	}
	if w.conn == nil {
		props, err := os.ReadFile(w.Properties)
		if err != nil {
			return "", err
		}
		var password string
		for _, line := range strings.Split(string(props), "\n") {
			if value, ok := strings.CutPrefix(line, "rcon.password="); ok {
				password = strings.TrimSpace(value)
				break
			}
		}
		if password == "" {
			return "", errors.New("Minecraft RCON password is unavailable")
		}
		dialer := net.Dialer{Deadline: deadline}
		conn, err := dialer.DialContext(ctx, "tcp", w.Address)
		if err != nil {
			return "", err
		}
		_ = conn.SetDeadline(deadline)
		if _, err := rcon(conn, 1, 3, password); err != nil {
			conn.Close()
			return "", err
		}
		w.conn = conn
	}
	_ = w.conn.SetDeadline(deadline)
	reply, err := rcon(w.conn, 2, 2, command)
	if err != nil {
		w.conn.Close()
		w.conn = nil
	}
	return reply, err
}

// RCON responses for this allowlist of commands fit in a single response frame.
func rcon(conn net.Conn, id, kind uint32, value string) (string, error) {
	packet := make([]byte, 14+len(value))
	binary.LittleEndian.PutUint32(packet, uint32(len(packet)-4))
	binary.LittleEndian.PutUint32(packet[4:], id)
	binary.LittleEndian.PutUint32(packet[8:], kind)
	copy(packet[12:], value)
	if _, err := conn.Write(packet); err != nil {
		return "", err
	}
	var header [4]byte
	if _, err := io.ReadFull(conn, header[:]); err != nil {
		return "", err
	}
	size := binary.LittleEndian.Uint32(header[:])
	if size < 10 || size > 8192 {
		return "", errors.New("invalid RCON response size")
	}
	response := make([]byte, size)
	if _, err := io.ReadFull(conn, response); err != nil {
		return "", err
	}
	if binary.LittleEndian.Uint32(response) != id {
		return "", errors.New("RCON command rejected")
	}
	return string(response[8 : len(response)-2]), nil
}

func (w *World) Say(ctx context.Context, player, message string) error {
	if !playerName.MatchString(player) {
		return errors.New("invalid Minecraft player name")
	}
	payload, err := json.Marshal(map[string]string{"text": "[MinecraftFriend] " + message, "color": "aqua"})
	if err != nil {
		return err
	}
	_, err = w.command(ctx, "tellraw "+player+" "+string(payload))
	return err
}

func wait(ctx context.Context, duration time.Duration) error {
	timer := time.NewTimer(duration)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

type Chat struct{ Player, Request string }

var logChat = regexp.MustCompile(`^\[[0-9:]+\] \[Server thread/INFO\]: (?:Player chat: )?(?:\[Not Secure\] )?<([A-Za-z0-9_]{3,16})> (.+)$`)

func parseChat(line string) (Chat, bool) {
	match := logChat.FindStringSubmatch(strings.TrimSpace(line))
	if len(match) == 0 {
		return Chat{}, false
	}
	return Chat{Player: match[1], Request: strings.TrimSpace(match[2])}, true
}

func WatchChat(ctx context.Context, path string, out chan<- Chat) {
	defer close(out)
	var previous os.FileInfo
	var offset int64
	ignoreHistory := true
	for ctx.Err() == nil {
		file, err := os.Open(path)
		if err == nil {
			info, err := file.Stat()
			if err == nil {
				if previous == nil || !os.SameFile(previous, info) || info.Size() < offset {
					offset = 0
					if ignoreHistory {
						offset = info.Size()
					}
				}
				previous, ignoreHistory = info, false
				if _, err := file.Seek(offset, io.SeekStart); err == nil {
					reader := bufio.NewReader(file)
					for {
						line, err := reader.ReadString('\n')
						if err != nil {
							break
						}
						offset += int64(len(line))
						if chat, ok := parseChat(line); ok {
							select {
							case out <- chat:
							case <-ctx.Done():
								file.Close()
								return
							}
						}
					}
				}
			}
			file.Close()
		} else if errors.Is(err, os.ErrNotExist) {
			ignoreHistory = false
		}
		if wait(ctx, 200*time.Millisecond) != nil {
			return
		}
	}
}

type Event struct {
	Seq     int64  `json:"seq"`
	Kind    string `json:"kind"`
	Subject string `json:"subject"`
}

type Observation struct {
	Epoch     string         `json:"epoch"`
	ActionID  string         `json:"actionId"`
	Outcome   string         `json:"outcome"`
	Ready     bool           `json:"ready"`
	Busy      bool           `json:"busy"`
	Events    []Event        `json:"events"`
	Position  string         `json:"position,omitempty"`
	Dimension string         `json:"dimension,omitempty"`
	Health    int            `json:"health"`
	Food      int            `json:"food"`
	Daylight  bool           `json:"daylight"`
	Listeners int            `json:"listeners"`
	PvP       bool           `json:"pvp"`
	Held      string         `json:"held,omitempty"`
	Inventory map[string]int `json:"inventory"`
	Blocks    []string       `json:"blocks,omitempty"`
	Entities  []string       `json:"entities,omitempty"`
	Ground    []string       `json:"ground,omitempty"`
	Menu      string         `json:"menu,omitempty"`
	Slots     []string       `json:"slots,omitempty"`
}

func (w *World) friendCommand(ctx context.Context, command string) (string, error) {
	result, err := w.command(ctx, command)
	if err != nil {
		return "", err
	}
	result = strings.TrimSpace(result)
	if payload, ok := strings.CutPrefix(result, "FRIEND "); ok {
		return payload, nil
	}
	if message, ok := strings.CutPrefix(result, "FRIEND_ERROR "); ok {
		return "", errors.New(message)
	}
	return "", errors.New("Minecraft did not respond to the companion command")
}

func (w *World) Sense(ctx context.Context) (Observation, error) {
	var view Observation
	payload, err := w.friendCommand(ctx, "mfriend sense")
	if err != nil {
		return view, err
	}
	err = json.Unmarshal([]byte(payload), &view)
	return view, err
}

func (w *World) Act(ctx context.Context, epoch, id string, action Action) error {
	if err := action.validate(); err != nil {
		return err
	}
	payload, err := json.Marshal(struct {
		Epoch  string `json:"epoch"`
		ID     string `json:"id"`
		Action Action `json:"action"`
	}{epoch, id, action})
	if err != nil {
		return err
	}
	_, err = w.friendCommand(ctx, "mfriend act "+base64.RawURLEncoding.EncodeToString(payload))
	return err
}

func (w *World) Cancel(ctx context.Context) error {
	_, err := w.friendCommand(ctx, "mfriend cancel")
	return err
}
