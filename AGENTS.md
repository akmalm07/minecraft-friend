# Repository guide

- Keep Minecraft server provisioning in Go and declarative Docker Compose configuration.
- Keep the hosted port on loopback while offline mode is enabled. Store each release's persistent local world in its own Docker volume.
- Keep the `minecraft-1.21.11` branch usable with its Paper server, companion, and existing world volume. Use a matching Java client when testing either branch.
- Format Go with `gofmt`. Update the README and architecture when runtime behavior or startup commands change.
- For the server milestone on `main`, verify Compose startup, a healthy server on the advertised port, a matching Java client connection, and separate world volumes.

## Checks

```powershell
go test ./...
go vet ./...
docker compose -f deployments/compose.yaml config --quiet
```

Use the startup instructions in [README.md](README.md) for an integration check. On hosts that block local Go executables, run the Go checks in a Go container.
