package provisioning

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
)

const DefaultPort = 25566

// Server controls the local Compose project and its persistent world.
type Server struct {
	Root string
	Port int
}

func (s Server) Start(ctx context.Context) error {
	return s.compose(ctx, true, "up", "-d", "--wait", "--wait-timeout", "360", "minecraft")
}

func (s Server) Stop(ctx context.Context) error {
	return s.compose(ctx, false, "stop")
}

func (s Server) compose(ctx context.Context, accepted bool, args ...string) error {
	port := strconv.Itoa(s.Port)
	compose := filepath.Join(s.Root, "deployments", "compose.yaml")
	command := exec.CommandContext(ctx, "docker", append([]string{"compose", "-f", compose}, args...)...)
	command.Env = append(os.Environ(), "MINECRAFT_PORT="+port, "MINECRAFT_EULA="+strconv.FormatBool(accepted))
	command.Stdout, command.Stderr = os.Stdout, os.Stderr
	if err := command.Run(); err != nil {
		return fmt.Errorf("Docker Compose %s: %w", args[0], err)
	}
	return nil
}
