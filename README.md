# Minecraft Friend

The `main` branch hosts a local **Minecraft Java Edition 26.4** server using Mojang's vanilla server and Docker Compose. The previous Paper server and companion, including the jump command, are on [`minecraft-1.21.11`](https://github.com/akmalm07/minecraft-friend/tree/minecraft-1.21.11).

## Start and join

Start Docker Desktop. From the repository root, set the EULA flag after reading and accepting the [Minecraft EULA](https://aka.ms/MinecraftEULA).

```powershell
$env:MINECRAFT_EULA = 'true'
docker compose -f deployments/compose.yaml up -d --wait --wait-timeout 360
```

In the Minecraft Launcher, start **Java Edition 26.4**. Choose **Multiplayer → Direct Connection** and enter **`127.0.0.1:25566`** on this PC. The first startup downloads the server and generates a Peaceful survival world.

The 26.4 world uses the `minecraft-friend-26-4_world` Docker volume. The earlier world uses `minecraft-friend-25565_world` and its server runs on **`127.0.0.1:25565`**. Keep each volume with its matching version. Both servers publish their ports on loopback.

## Stop and resume

```powershell
docker compose -f deployments/compose.yaml stop
```

Run the startup command again to resume the 26.4 world. Set `MINECRAFT_PORT` before starting to change its player-facing port.

## Go launcher

With Go 1.26 and Docker Compose installed, the same server can be started and stopped from the repository root.

```powershell
go run ./cmd/server -accept-eula
go run ./cmd/server -stop
```

Use `-port` to change the player-facing port. The Go launcher and the direct Compose commands use the same project and world volume.
