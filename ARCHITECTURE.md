# Minecraft Friend architecture

The main branch uses a Minecraft Java 26.4 Fabric server and a Go companion service. Docker Compose runs both containers. Previous Paper and Mineflayer work is preserved on [`minecraft-1.21.11`](https://github.com/akmalm07/minecraft-friend/tree/minecraft-1.21.11).

```mermaid
flowchart TD
    Chat[Addressed Minecraft chat] --> Router[Local command router]
    Router -->|Exact command or script| Run[Validated script runner]
    Router -->|Ambiguous request| Jev[TypeSafe Jev]
    Jev -->|Reuse| Run
    Jev -->|Reply or author| Plan[Language model]
    Jev -->|Live control| Live[Bounded observe and act loop]
    Plan --> Run
    Live --> Run
    Run -->|Fixed RCON templates| Game[Fabric companion mod]
    Game -->|Small observations| Live
    Run -->|Successful new script| Store[(Persistent player scripts)]
```

## Decision levels

1. **Script execution.** Built-ins, named scripts, and exact requests use local dispatch. The runner validates every action and executes it without inference.
2. **Script authoring or chat.** One language model call returns a brief reply and a JSON plan. Script mode runs and saves a successful plan. Chat mode uses the reply only.
3. **Live control.** The model gets player health, position, nearby hostile types, companion goal status, and the preceding action outcome. It chooses the next allowed action for up to four turns. It gets fresh state after each action. Minecraft handles movement, gathering, and defense between model calls.

Jev gets the addressed request, nearby hostile types, companion goal status, and up to six candidate script descriptions. It returns one typed choice, with a local fallback if the result has under 70% probability or the service is unavailable. The language model receives a bounded state snapshot and a strict output schema. OpenAI Responses and local Ollama are supported. A process-level rolling hour permits up to 60 Jev calls and 30 generative calls.

## Minecraft and persistence

- The companion service watches addressed player chat from the read-only server log. Replies use `tellraw`.
- Actions use fixed RCON commands and a console-only Fabric command. Block placements are limited by block type, distance and the existing block.
- RCON authenticates with the Minecraft container's generated password over the Compose network. The host publishes only the loopback Minecraft port.
- The Go service runs one model or script task at a time with a two-minute deadline. Native follow, guard, and gather goals run independently for each player. `friend stop` cancels that player's active goal.
- Player script files are validated on load and written atomically after successful execution. The 26.4 world, 26.4 scripts, and 1.21.11 world have separate volumes.
- The mod drives a tagged villager in the Overworld through Minecraft navigation and physics. It interrupts a goal to fight a nearby threat, then resumes. Gathering moves vanilla block drops through the villager's inventory to the player. The world stores the actor and goal state across restarts.

[Fabric for Minecraft 26.4](https://fabricmc.net/2026/12/08/264.html) · [TypeSafe System One API](https://docs.typesafe.ai/api/system-one) · [OpenAI structured outputs](https://developers.openai.com/api/docs/guides/structured-outputs)
