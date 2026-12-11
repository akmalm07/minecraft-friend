# Minecraft Friend architecture

The main branch runs a Minecraft Java 26.4 Fabric server and a Go cognition service in Docker Compose. The 1.21.11 Paper and Mineflayer installation remains on the [minecraft-1.21.11 branch](https://github.com/akmalm07/minecraft-friend/tree/minecraft-1.21.11).

```mermaid
flowchart LR
    Chat[Player chat] --> Controls{Explicit control?}
    Controls -->|Pause, resume, status, named replay| Dispatch[Go controller]
    Controls -->|Conversation| Events[Coalesced events]
    Fabric[Fabric and Carpet] -->|Observation, damage, death, dimension, action result| Events
    Events --> Think[One asynchronous model decision]
    Mind[(Personality, intentions, memories, demonstrated skills)] <--> Think
    Think --> Dispatch
    Dispatch -->|Validated survival actions over RCON| Fabric
    Dispatch -->|Outcomes and demonstrated sequences| Mind
```

## Observe, decide, act, reflect

Fabric hosts one survival player. The first eligible Overworld join creates its profile. The server then loads that profile on startup and keeps the player connected while humans come and go. Existing primary Carpet player data is adopted from the old goals file. The native respawn hook asks vanilla to respawn the player, including bed, hardcore, and inventory rules.

The controller polls a compact Fabric snapshot once per second. Fabric caches the more expensive block and terrain sample for up to 40 ticks while stationary. It reports the actor's own health, hunger, held item, inventory, visible block and entity targets, reachable-looking ground, and any open menu. Block targets require eye-to-block contact. Entity and ground samples use line-of-sight ray casts. Geometry behind solid blocks and data about other players' inventories stay outside the view. Motor pathfinding consults world collision and terrain to execute a chosen action.

Spawn, damage, player attacks, death, dimension changes, nearby players, new chat, action outcomes, and deliberate reconsideration wake cognition. The controller coalesces chat and world events and keeps one cancellable request in flight while Fabric executes actions on its own ticks. The model chooses goals, mood, memories, and a short action sequence or a demonstrated skill. Minecraft executes one action at a time, with movement and targeting prerequisites resolved locally. Death, urgent damage, explicit pause, and restart invalidate in-flight work. Action IDs and a server epoch prevent an older decision from being applied to another server session.

## Typed survival actions

- Navigation, melee combat, block breaking, and item pickup use Carpet movement and vanilla player mechanics. Mining checks visibility, permissions, reach, and whether the held tool can harvest the block.
- Placement uses an actual held block item and a ray-traced support face. Vanilla handles inventory consumption, orientation, collision, and placement rules.
- Crafting resolves eligible outputs from the recipe registry, checks the available ingredients, and uses the vanilla grid and result slot. The inventory grid handles 2×2 recipes. A reachable crafting table handles recipes that require a 3×3 grid.
- Block and entity use, equipment, eating, drops, and inventory transfers use vanilla interactions. Planting, tilling, chest access, furnaces, merchant offers, and entering active portals are composed from these actions. The model can select melee PvP when the world's PvP and team rules allow it.
- The client-facing chat remains lightweight. The model can speak in world chat or stay quiet. Local controls use the `friend` prefix.

## Memory and model budgets

The Go service atomically writes personality, current intentions, recent chat, notes, and learned skills to the memory volume. Recall ranks memories by topic overlap, recency, and importance. Older records are periodically consolidated by category and subject. PvP and death are recorded from server events. The model can record subjective relationships, promises, locations, discoveries, and strategies. Nearby player names and recent chat help retrieve the relevant records.

The service promotes a parameterized action sequence after three successful demonstrations of the same shape. Spatial targets and entity handles become bindings. The next model decision can select a demonstrated skill in context and supply current bindings. There is a separate, read-only compatibility path for explicit legacy script replays using supported actions.

OpenAI Responses and local Ollama use the same structured decision contract. Configuration bounds calls per rolling hour, charged tokens per rolling hour, context bytes, and output tokens. Before dispatch, the service reserves a conservative estimate and reconciles it against provider-reported usage. Failures without usage retain the reservation. Polling requires no inference. The service logs provider usage, chosen action kinds, and real outcomes. When inference is unavailable, accepted native actions can finish and new decisions wait for backoff or budget recovery.

The 26.4 world, 26.4 memory, legacy script files, and 1.21.11 world have separate volumes. Go reads the Minecraft log and RCON credentials through a read-only mount. The only published port binds to loopback.

[Fabric 26.4](https://www.fabricmc.net/2026/12/08/264.html) · [Carpet player input](https://github.com/gnembon/fabric-carpet/blob/master/src/main/java/carpet/helpers/EntityPlayerActionPack.java) · [OpenAI structured outputs](https://developers.openai.com/api/docs/guides/structured-outputs)
