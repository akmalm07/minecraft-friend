# Minecraft Friend

Minecraft Friend runs a **Minecraft Java Edition 26.4** Fabric server with an autonomous survival player. It can work on its own goals, explore, use and build with real resources, and decide when to talk or play with you. Your messages are part of the game. Try asking what it's making, proposing a trip, making a deal, or leaving it to its own plans.

## Start and join

Start Docker Desktop. Copy `.env.example` to `.env`. Set `OPENAI_API_KEY` for OpenAI or set `FRIEND_OLLAMA_MODEL` to a model installed in Ollama. Ollama takes precedence when configured and defaults to `http://host.docker.internal:11434` from Docker Desktop.

After reading and accepting the [Minecraft EULA](https://aka.ms/MinecraftEULA), run the following from the repository root.

```powershell
$env:MINECRAFT_EULA = 'true'
docker compose -f deployments/compose.yaml up -d --build --wait --wait-timeout 360
```

In Java Edition 26.4, choose **Multiplayer → Direct Connection** and enter **`127.0.0.1:25566`**. The first eligible player to join the Overworld starts MinecraftFriend's survival profile. MinecraftFriend continues playing when you leave. Ordinary chat needs no prefix.

| Chat control | Effect |
| --- | --- |
| `friend status` | Show whether the player is available, its provider, and its current goal |
| `friend pause` | Cancel the current work and pause decisions |
| `friend resume` | Resume decisions |
| `friend scripts` | List your saved legacy scripts |
| `friend run NAME` | Replay a compatible saved script locally |
| `friend help` | List these controls |

Set `FRIEND_OWNER` to your username to control initial profile creation and access to administrative chat controls. Other players can still converse with the companion. Saved scripts containing speech, waits, and jumps can run on the new player. Named replays with retired goal or placement steps return an error before executing any steps. Demonstrated skills are saved and selected automatically after repeated success.

The world follows Minecraft survival rules. Use `MINECRAFT_DIFFICULTY=peaceful` if you want a world without hostile mobs. The world operator can set PvP through `gamerule minecraft:pvp` in the Minecraft console. The 26.4 world and companion memory persist across container restarts. The earlier [1.21.11 Paper branch](https://github.com/akmalm07/minecraft-friend/tree/minecraft-1.21.11) uses its original world and **`127.0.0.1:25565`**.

To start a separate world on the same port, set `MINECRAFT_WORLD_VOLUME` and `FRIEND_MEMORY_VOLUME` in `.env` to unused Docker volume names, then run the same Compose start command. To return to a previous world, set both names to that world's volumes and start Compose again.

## Model settings and logs

| Setting | Default |
| --- | --- |
| `FRIEND_MODEL` | `gpt-5.4-mini` |
| `FRIEND_CALLS_PER_HOUR` | 90 |
| `FRIEND_TOKENS_PER_HOUR` | 180,000 |
| `FRIEND_OUTPUT_TOKENS` | 800 |
| `FRIEND_CONTEXT_BYTES` | 5,500 |

Inference receives a bounded local observation, recent conversation, and relevant memories. A hosted provider receives that context. The companion can join and accept administrative controls without an inference provider. Logs show call counts, tokens, action kinds, and outcomes.

```powershell
docker compose -f deployments/compose.yaml logs -f friend
docker compose -f deployments/compose.yaml stop
```

The optional Go launcher starts and stops the same instance with `go run ./cmd/server -accept-eula` and `go run ./cmd/server -stop`.

## Live checks

Join with Java 26.4 and check `friend status`. Leave chat idle and watch the companion's position, inventory, and action outcomes. Try an ordinary conversation with a specific detail, then restart both services and ask about the detail again. Confirm a saved compatible script can run by name and the 1.21.11 world volume stays independent.

The Node test client in `tests/live.cjs` exercises the real 26.4 protocol and uses RCON for fixtures and assertions. The native test deliberately changes blocks and player state. Run it in a disposable world with the Go service stopped.

```powershell
docker build -f deployments/minecraft.Dockerfile -t minecraft-friend-autonomy:dev .
docker run -d --name minecraft-friend-autonomy-native -p 127.0.0.1:25569:25565 -e EULA=true -e VERSION=26.4 -e ONLINE_MODE=false -e ENFORCE_SECURE_PROFILE=false -e ENABLE_RCON=true -e PAUSE_WHEN_EMPTY_SECONDS=-1 -e SPAWN_PROTECTION=0 -v minecraft-friend-autonomy-native-world:/data minecraft-friend-autonomy:dev
docker logs -f minecraft-friend-autonomy-native
```

Once Minecraft reports that it is ready, run `node tests/live.cjs` in another terminal. Set `MC_CONTAINER`, `MC_PORT`, and `MC_PLAYER` to target another disposable instance. For a provider-backed chat smoke check, set `MC_MODE=chat` and `MC_CHAT` to the message you want the test client to send, then run the same test while the Go service is connected to that instance.

With a provider connected to a disposable instance, `MC_MODE=build` supplies a test site and materials for a model-designed marker. `MC_MODE=rivalry` checks the companion's reaction to a real client attack after a conversation about a truce. These scenarios exercise the model's choices, so the exact dialogue and actions vary.
