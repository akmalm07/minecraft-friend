# Repository guide

- Keep server lifecycle and decisions in Go. Keep Mineflayer, pathfinding, and Minecraft protocol details in the TypeScript adapter.
- Use `proto/minecraft/v1/adapter.proto` for typed events and actions. Regenerate both sets of bindings after a schema change.
- Route deterministic commands before introducing inference. Keep game ticks, movement, and status reporting local.
- Keep hosted Minecraft access on loopback while offline mode is enabled. Keep adapter RPC on loopback with a per-process token. Keep world data in its Compose volume.
- Format Go with `gofmt`, compile TypeScript with `npm run build`, and update the README and architecture whenever behavior or startup commands change.
- MVP completion requires a healthy Paper server, a spawned bot and independent visitor on the same world, verified status/follow/stop, and a successful reconnect after a server restart with the world preserved.

## Checks

```powershell
go test ./...
go vet ./...
npm.cmd --prefix adapters/mineflayer ci
npm.cmd --prefix adapters/mineflayer run build
npm.cmd --prefix adapters/mineflayer run smoke
```

Use the Docker startup and smoke-test instructions in [README.md](README.md). On hosts that block local Go executables, run the Go checks in a Go container.

## Regenerate the protocol bindings

Install `protoc`, `protoc-gen-go` v1.36.11, and `protoc-gen-go-grpc` v1.6.1. Run these commands from the repository root after installing the adapter dependencies.

```powershell
protoc --go_out=. --go_opt=module=minecraft-friend --go-grpc_out=. --go-grpc_opt=module=minecraft-friend proto/minecraft/v1/adapter.proto
adapters/mineflayer/node_modules/.bin/proto-loader-gen-types.cmd --longs=String --enums=String --oneofs --grpcLib=@grpc/grpc-js --outDir=adapters/mineflayer/src/generated proto/minecraft/v1/adapter.proto
```
