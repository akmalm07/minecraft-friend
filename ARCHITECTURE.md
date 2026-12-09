# Minecraft Friend architecture

The MVP owns one persistent world and runs one player companion. Go is the agent host and decision loop. The TypeScript adapter is the only component that uses Minecraft protocol libraries. Docker Compose owns the Paper process and its world volume. The host can start Compose from Go, or run both services in Compose on machines that restrict native executables.

```mermaid
flowchart LR
    Player[Java Edition client] -->|Host loopback TCP| Paper[Paper server]
    Launcher[Go launcher or Docker Compose] --> Paper
    Paper <-->|Minecraft protocol| Adapter[TypeScript Mineflayer adapter]
    Adapter <-->|Loopback gRPC stream| Go[Go agent session]
    Paper --> Volume[(Persistent world volume)]
```

## Session and behavior

The launcher starts Paper and waits for its container health check. It starts a local gRPC server and the adapter process. The adapter reports `Ready` when Mineflayer spawns. The Go session accepts `Chat` only while ready and routes addressed messages to a fixed action enum. The adapter executes `FOLLOW`, `JUMP`, `STOP`, `STATUS`, and `HELP`. A jump queues a single physics input while preserving the active goal. On disconnect the adapter sends `Disconnected`, clears its movement goal, and retries in five seconds. Rejoining returns it to idle. Paper persists the world and inventories across restarts.

```mermaid
stateDiagram-v2
    [*] --> Connecting
    Connecting --> Idle: Ready
    Idle --> Following: FOLLOW
    Following --> Idle: STOP or player leaves
    Idle --> Connecting: Disconnected
    Following --> Connecting: Disconnected
```

`Connect` is a bidirectional stream. The adapter sends readiness, player chat, and disconnection events. The Go service sends typed actions with the requesting player. It accepts a single token-authenticated adapter connection. Hosted port publishing is loopback-only, operator permissions are optional username matching, and no server admin commands pass through the agent.

## Dependencies

| Project | License and decision |
| --- | --- |
| Mineflayer and Pathfinder | MIT. Used for the Java bot and movement. Paper 1.21.11 is the integration target. [Mineflayer](https://github.com/PrismarineJS/mineflayer) · [Pathfinder](https://github.com/PrismarineJS/mineflayer-pathfinder) |
| minecraft-data and prismarine-recipe | MIT. Versions resolved by Mineflayer are recorded in the lockfile. They are candidates for the version-specific knowledge graph. [minecraft-data](https://github.com/PrismarineJS/minecraft-data) · [prismarine-recipe](https://github.com/PrismarineJS/prismarine-recipe) |
| mineflayer-crafting-util | MIT in npm. Candidate for recursive crafting. Upstream examples use 1.21.4, so it needs 1.21.11 integration coverage before adoption. [Crafting utility](https://github.com/GenerelSchwerz/mineflayer-crafting-util) |
| Mindcraft and Voyager | MIT. References for action execution and reusable skills. Voyager documents a Minecraft 1.19 Fabric setup. [Mindcraft](https://github.com/mindcraft-bots/mindcraft) · [Voyager](https://github.com/MineDojo/Voyager) |
| MineDojo | MIT code with separate dataset licenses. Reference for research tasks and benchmarks. [MineDojo licenses](https://github.com/MineDojo/MineDojo#license) |

## Scope and measurement

The current decision loop is deterministic and sends zero calls to inference providers. The integration test uses a second Minecraft protocol client on the actual Paper server. It checks that both players can join and that the requested action changes the bot's reported state.

Resource planning, the recipe dependency graph, SQLite agent memory, multiple-agent coordination, and model escalation belong to later iterations. Benchmark those objectives with repeated seeds, task completion rate, tokens per completed objective, inference calls, latency, CPU, and memory. The MVP makes no comparative performance claim against Mindcraft.
