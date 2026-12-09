# Minecraft Friend architecture

The server milestone on `main` hosts a single local Java Edition 26.4 world. Docker Compose owns the server process and persistent world. The Go launcher wraps the same Compose project, validates the local port and EULA flag, waits for server health, and prints the address players can join.

```mermaid
flowchart LR
    Launcher[Go launcher or Docker Compose] --> Server[Mojang Minecraft Java 26.4]
    Player[Java 26.4 client] -->|Host loopback TCP 25566| Server
    Server --> World[(26.4 world volume)]
```

## Runtime and persistence

- `deployments/compose.yaml` defines the server version, Java 25 image, published port, and Docker volume.
- `cmd/server` and `internal/provisioning` implement the optional Go launcher.
- The previous Paper, Go agent, and Mineflayer build lives on [`minecraft-1.21.11`](https://github.com/akmalm07/minecraft-friend/tree/minecraft-1.21.11), alongside the integration tests and architecture for that version.
- Docker projects and volumes are separate so each version can run or restart independently.

## Release decision

Java Edition 26.4 is the stable game release targeted by this milestone. Paper's 26.4 builds were alpha when this branch was cut, so the server uses Mojang's stable vanilla build. Player connectivity is the acceptance check for `main`. The Mineflayer adapter and model integration can be evaluated as a separate feature after the new protocol is supported. [Mojang release notes](https://www.minecraft.net/en-us/article/minecraft-java-edition-26-4) · [Paper builds](https://fill.papermc.io/v3/projects/paper/versions/26.4/builds)
