# Repository guide

- Keep provisioning, chat routing, and the script runner in Go and Docker Compose. Implement native gameplay in the server-side Fabric mod under `fabric/`. Preserve the 1.21.11 Paper world and bot on its branch.
- Keep hosted access on loopback in offline mode and keep RCON inside Docker. Construct Minecraft console commands from validated values and fixed templates.
- Route exact commands and saved scripts before model inference. Keep the model response schema, local action validation, call limits and cancellation aligned.
- Keep provider keys in the local environment or ignored `.env`. Share only placeholders in documentation.
- Format Go with `gofmt`. Update the README and architecture when chat behavior, model configuration, or server commands change.
- Verify Java 26.4 can join the advertised address, direct chat works, generated plans can be saved and replayed, and the legacy world remains on its own volume.

## Checks

```powershell
go test ./...
go vet ./...
docker compose -f deployments/compose.yaml config --quiet
```

Use [README.md](README.md) for a live Minecraft integration check. On hosts that block local Go executables, run Go checks in a Go container.
