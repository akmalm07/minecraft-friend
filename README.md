# Minecraft Friend

Minecraft Friend starts a persistent **Minecraft Java Edition 1.21.11** Paper world on your PC and joins it as a companion called `MinecraftFriend`. The companion uses deterministic behavior for chat commands and pathfinding. It uses zero model calls and requires zero API keys.

## Start and join

Start Docker Desktop and run the following from the repository root. Set the EULA flag after reading and accepting the [Minecraft EULA](https://aka.ms/MinecraftEULA).

```powershell
$env:MINECRAFT_EULA = 'true'
docker compose -p minecraft-friend-25565 -f deployments/compose.yaml up -d --build --wait --wait-timeout 360
docker compose -p minecraft-friend-25565 -f deployments/compose.yaml logs -f agent
```

The first startup downloads the runtime dependencies and creates the world. Once the agent logs that it joined, launch Java Edition **1.21.11** on this PC, select **Multiplayer → Direct Connection**, and enter **`127.0.0.1:25565`**.

| In-game chat | Companion behavior |
| --- | --- |
| `friend follow me` | Follow the sender while keeping a few blocks of distance |
| `friend jump` | Jump once from solid ground |
| `friend stop` | Clear the movement goal |
| `friend status` | Report activity, health, and position |
| `friend help` | List supported requests |

The world starts in survival on Peaceful. The server publishes a loopback port and uses Minecraft offline mode for the bot. All players who can join locally may address the bot by default. To restrict it to your username, set `MINECRAFT_OWNER` before running Compose. `MINECRAFT_PORT` changes the player-facing port and `MINECRAFT_BOT` changes the bot name. Use a separate Compose project name for each independently hosted world.

## Stop and resume

```powershell
docker compose -p minecraft-friend-25565 -f deployments/compose.yaml stop
```

Start with the same project name to resume the world and player inventories stored in `minecraft-friend-25565_world`. The bot reconnects when a running Paper server becomes available again. After reconnecting, it waits for a new follow request.

## Native launcher and integration smoke test

With Go 1.26, Node.js 22 or newer, and Docker Compose installed, you can also run the Go launcher directly. Stop the Compose-hosted companion first if you want to use the same bot name and port.

```powershell
npm.cmd --prefix adapters/mineflayer ci
npm.cmd --prefix adapters/mineflayer run build
go run ./cmd/server -accept-eula
```

Use `-join-only` to connect the bot to an existing compatible offline-mode server, `-port` to select a port, and `-owner` to restrict chat commands. `go run ./cmd/server -stop` stops the Compose project associated with the selected port. Use Ctrl+C to stop the native bot process.

With the companion standing on open ground and no command owner configured, run `npm.cmd --prefix adapters/mineflayer run smoke` from the root. The smoke test joins the live world as a second player and checks chat replies, actual jump movement, follow state, and stop state.
