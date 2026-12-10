# Minecraft Friend

Minecraft Friend runs a **Minecraft Java Edition 26.4** Fabric server and a chat-driven companion. The companion appears in the Overworld as a named villager. You can join with a standard Java 26.4 client. The 1.21.11 Paper server and player-client bot are on [`minecraft-1.21.11`](https://github.com/akmalm07/minecraft-friend/tree/minecraft-1.21.11).

## Start and join

Start Docker Desktop. To configure the companion, copy `.env.example` to `.env` and fill in the credentials locally. Use `OPENAI_API_KEY` for the planner and `TYPESAFE_API_KEY` for Jev. The service also accepts the existing alias `TYPESAFEAI_API_KEY` or an `OPENROUTER_API_KEY` for Jev through OpenRouter. For local generation, set `FRIEND_OLLAMA_MODEL` in `.env` to a model you have installed in Ollama. The Docker Desktop default Ollama address is `http://host.docker.internal:11434`.

From the repository root, set the EULA flag after reading and accepting the [Minecraft EULA](https://aka.ms/MinecraftEULA).

```powershell
$env:MINECRAFT_EULA = 'true'
docker compose -f deployments/compose.yaml up -d --build --wait --wait-timeout 360
```

In **Java Edition 26.4**, choose **Multiplayer → Direct Connection** and enter **`127.0.0.1:25566`**. Use the in-game chat without a leading slash.

| Chat | Behavior |
| --- | --- |
| `friend help`, `friend status` | Show controls and provider configuration |
| `friend come`, `friend follow me`, `friend jump` | Follow over short ledges and through water, or hop in place |
| `friend watch my back`, `friend stop` | Guard against nearby hostile mobs or stop the current goal |
| `friend bring me 16 logs` | Gather nearby logs and deliver them to your inventory. Ask for 1–32 logs |
| `friend ask What can you see?` | Use one model call for a chat reply |
| `friend learn Come here, jump, then say hello` | Write, validate, and execute a script. Save it after it succeeds |
| `friend scripts`, `friend run NAME` | List or replay saved scripts without model calls |
| `friend live Help defend me` | Choose one action at a time against refreshed game state, up to four model decisions |

Provide a free-form request after `friend` to let Jev choose between reusing a saved script, replying, authoring a new script, and live control. Exact saved requests replay directly. Without Jev, questions ending in a question mark use chat mode and other unmatched requests use script mode. Explicit `ask`, `learn`, and `live` override routing.

Follow, guard, and gathering run locally with no model calls. The companion can resume following after it delivers the logs you asked for. It handles nearby threats in real time, including while gathering. It has health, a starting wooden axe, and its own inventory. Stand near trees when asking for logs and leave room in your inventory for delivery. The default difficulty is Easy. Set `MINECRAFT_DIFFICULTY=peaceful` before starting for a world without hostile mobs.

Scripts can speak, come, jump, follow, wait, guard, collect logs, and place a limited set of blocks in empty space near the requesting player. Gathering verifies delivery before a script is saved.

## Persistence and controls

The 26.4 world uses `minecraft-friend-26-4_world` and stores the companion and its active goal there. Goals pause when their player disconnects and can resume on return. Learned scripts use `minecraft-friend-26-4_scripts`. The earlier 1.21.11 world runs independently at **`127.0.0.1:25565`** in its original volume.

Set `FRIEND_OWNER` to limit chat controls to your Minecraft username. The game port binds to loopback and RCON stays inside the Docker network. Hosted providers receive addressed requests and the relevant script descriptions or small world observations. Model use is logged by route and bounded per hour.

```powershell
docker compose -f deployments/compose.yaml logs -f friend
docker compose -f deployments/compose.yaml stop
```

The optional Go launcher starts and stops the same Compose project.

```powershell
go run ./cmd/server -accept-eula
go run ./cmd/server -stop
```
