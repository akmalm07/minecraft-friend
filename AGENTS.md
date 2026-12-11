# Repository guide

- Keep provisioning, explicit chat controls, the legacy script runner, cognition, and memory in Go and Docker Compose. Implement movement, perception, and survival interactions in the server-side Fabric mod under `fabric/`.
- Keep autonomous play independent of chat and player position. Exact administrative controls and named legacy replays dispatch locally. Ordinary chat, action outcomes, and world events inform the same decision loop.
- Keep Minecraft bound to loopback in offline mode and RCON inside Docker. Build console commands from validated values and fixed templates. Gameplay uses the companion's survival inventory, visible targets, and vanilla reach and permissions.
- Keep the model response schema, Go and Fabric action validation, call limits, and cancellation aligned. Use one asynchronous inference request at a time and preserve native action bounds when the provider fails or disconnects.
- Keep memories and demonstrated skills on the 26.4 memory volume. Keep the 1.21.11 Paper world and bot on their branch and original volume. Keep provider keys in the local environment or ignored `.env`. Share placeholders in documentation.
- Format Go with `gofmt`. Update the README and architecture when chat, model configuration, or server commands change.

## Checks

```powershell
go test ./...
go vet ./...
docker compose -f deployments/compose.yaml config --quiet
```

If local Go executables are blocked, run the Go checks in a Go container. Use the README to check Java 26.4 connections, direct chat, named replay, independent progress, memory after restart, and the disposable-world survival checks.
