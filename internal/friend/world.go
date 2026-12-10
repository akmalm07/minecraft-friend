package friend

import (
	"bufio"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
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

var hostiles = []string{"zombie", "skeleton", "spider", "creeper", "husk", "drowned"}

type Observation struct {
	Health, Position string
	Companion        string
	NearbyHostiles   []string
}

var healthPattern = regexp.MustCompile(`^[0-9.]+[fFdD]?$`)
var positionPattern = regexp.MustCompile(`^\[[0-9., dDeE+-]+\]$`)

func (w *World) Observe(ctx context.Context, player string) Observation {
	if !playerName.MatchString(player) {
		return Observation{}
	}
	health, _ := w.command(ctx, "data get entity "+player+" Health")
	pos, _ := w.command(ctx, "data get entity "+player+" Pos")
	view := Observation{Health: dataValue(health, healthPattern), Position: dataValue(pos, positionPattern)}
	view.Companion, _ = w.Native(ctx, player, "status", 0)
	for _, mob := range hostiles {
		result, err := w.command(ctx, "execute at "+player+" if entity "+target(mob))
		if err == nil && strings.Contains(result, "Test passed") {
			view.NearbyHostiles = append(view.NearbyHostiles, mob)
		}
	}
	return view
}

func dataValue(response string, pattern *regexp.Regexp) string {
	_, value, ok := strings.Cut(response, "entity data: ")
	if ok && pattern.MatchString(value) {
		return value
	}
	return "unknown"
}

func target(mob string) string {
	return "@e[type=minecraft:" + mob + ",distance=..6,limit=1,sort=nearest]"
}

func (w *World) Native(ctx context.Context, player, action string, count int) (string, error) {
	if !playerName.MatchString(player) {
		return "", errors.New("invalid Minecraft player name")
	}
	command := "mfriend " + player + " " + action
	switch action {
	case "come", "jump", "follow", "guard", "stop", "status":
	case "gather":
		if count < 1 || count > 32 {
			return "", errors.New("gather requires 1–32 logs")
		}
		command += fmt.Sprintf(" %d", count)
	default:
		return "", errors.New("unsupported companion action")
	}
	result, err := w.command(ctx, command)
	if err != nil {
		return "", err
	}
	result = strings.TrimSpace(result)
	if response, ok := strings.CutPrefix(result, "FRIEND "); ok {
		return response, nil
	}
	if message, ok := strings.CutPrefix(result, "FRIEND_ERROR "); ok {
		return "", errors.New(message)
	}
	return "", errors.New("Minecraft did not respond to the companion command")
}

func (w *World) Step(ctx context.Context, player string, step Step) error {
	if !playerName.MatchString(player) {
		return errors.New("invalid Minecraft player name")
	}
	if err := (Plan{Steps: []Step{step}}).validate(); err != nil {
		return err
	}
	switch step.Action {
	case "say":
		return w.Say(ctx, player, step.Text)
	case "wait":
		return wait(ctx, time.Duration(step.Seconds)*time.Second)
	case "place":
		result, err := w.command(ctx, fmt.Sprintf("execute at %s run setblock ~%d ~%d ~%d minecraft:%s keep",
			player, step.X, step.Y, step.Z, step.Block))
		if err == nil && !strings.Contains(result, "Changed the block") {
			return errors.New("that placement was blocked")
		}
		return err
	}
	if _, err := w.Native(ctx, player, step.Action, step.Count); err != nil {
		return err
	}
	switch step.Action {
	case "follow", "guard", "gather", "come":
		defer func() {
			if step.Action == "gather" && ctx.Err() == nil {
				return
			}
			cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
			defer cancel()
			_, _ = w.Native(cleanup, player, "stop", 0)
		}()
	}
	switch step.Action {
	case "follow", "guard":
		return wait(ctx, time.Duration(step.Seconds)*time.Second)
	case "gather", "come":
		for {
			if err := wait(ctx, time.Second); err != nil {
				return err
			}
			result, err := w.Native(ctx, player, "status", 0)
			if err != nil {
				return err
			}
			switch {
			case strings.HasPrefix(result, "done "), step.Action == "come" && strings.Contains(result, " near=true"):
				return nil
			case strings.HasPrefix(result, "blocked "), strings.HasPrefix(result, "idle "):
				return errors.New("the companion could not complete that goal")
			}
		}
	}
	return nil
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

var logChat = regexp.MustCompile(`^\[[0-9:]+\] \[Server thread/INFO\]: (?:(?:Player chat|System chat): )?(?:\[Not Secure\] )?<([A-Za-z0-9_]{3,16})> (.*)$`)

func parseChat(line string) (Chat, bool) {
	match := logChat.FindStringSubmatch(strings.TrimSpace(line))
	if len(match) == 0 {
		return Chat{}, false
	}
	prefix, message, _ := strings.Cut(strings.TrimSpace(match[2]), " ")
	if !strings.EqualFold(strings.TrimRight(prefix, ",:"), "friend") {
		return Chat{}, false
	}
	return Chat{Player: match[1], Request: strings.TrimSpace(message)}, true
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
