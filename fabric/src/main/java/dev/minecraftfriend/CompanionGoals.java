package dev.minecraftfriend;

import carpet.patches.EntityPlayerMPFake;
import carpet.patches.FakeClientConnection;
import com.google.gson.Gson;
import com.mojang.authlib.GameProfile;
import net.minecraft.network.chat.Component;
import net.minecraft.network.protocol.PacketFlow;
import net.minecraft.network.protocol.game.ServerboundClientCommandPacket;
import net.minecraft.server.MinecraftServer;
import net.minecraft.server.level.ClientInformation;
import net.minecraft.server.level.ServerPlayer;
import net.minecraft.server.network.CommonListenerCookie;
import net.minecraft.util.ProblemReporter;
import net.minecraft.world.damagesource.DamageSource;
import net.minecraft.world.level.GameType;
import net.minecraft.world.level.Level;
import net.minecraft.world.level.gamerules.GameRules;
import net.minecraft.world.level.storage.LevelResource;
import net.minecraft.world.level.storage.TagValueInput;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;

import java.io.IOException;
import java.nio.charset.StandardCharsets;
import java.nio.file.Files;
import java.nio.file.Path;
import java.nio.file.StandardCopyOption;
import java.util.ArrayDeque;
import java.util.Base64;
import java.util.List;
import java.util.Properties;
import java.util.UUID;

final class CompanionGoals {
    private static final Logger LOG = LoggerFactory.getLogger("MinecraftFriend");
    private static final Gson JSON = new Gson();
    private static final String NAME = "MinecraftFriend";
    private final MinecraftServer server;
    private final Path store;
    private final String epoch = UUID.randomUUID().toString();
    private final String allowedOwner = System.getenv().getOrDefault("FRIEND_OWNER", "").strip();
    private final ArrayDeque<Event> events = new ArrayDeque<>();
    private UUID identity;
    private PlayerPilot pilot;
    private SurvivalSkills skills;
    private String dimension;
    private String actionId = "";
    private String outcome = "";
    private long serial, ticks, respawnAt, actionExpiry;
    private boolean busy;

    record Event(long seq, String kind, String subject) {}
    record Request(String epoch, String id, SurvivalSkills.Action action) {}

    CompanionGoals(MinecraftServer server) {
        this.server = server;
        store = server.getWorldPath(LevelResource.ROOT).resolve("minecraft-friend-player.properties");
        var saved = properties(store);
        if (saved.containsKey("id")) {
            try {
                identity = UUID.fromString(saved.getProperty("id"));
            } catch (IllegalArgumentException e) {
                LOG.warn("Invalid saved companion profile");
            }
        }
        if (identity == null) {
            var legacy = properties(store.resolveSibling("minecraft-friend-goals.properties"));
            for (String key : legacy.stringPropertyNames()) {
                String[] fields = legacy.getProperty(key).split(",", -1);
                if (fields.length >= 9 && fields[8].equals(NAME)) {
                    identity = playerId(key);
                    saveIdentity();
                    break;
                }
            }
        }
    }

    private static Properties properties(Path file) {
        var props = new Properties();
        if (Files.isRegularFile(file)) {
            try (var input = Files.newInputStream(file)) {
                props.load(input);
            } catch (IOException | IllegalArgumentException e) {
                LOG.warn("Could not load companion profile {}", file, e);
            }
        }
        return props;
    }

    private static UUID playerId(String priorOwner) {
        return UUID.nameUUIDFromBytes(("MinecraftFriend:" + priorOwner).getBytes(StandardCharsets.UTF_8));
    }

    private void saveIdentity() {
        var props = new Properties();
        props.setProperty("id", identity.toString());
        var temp = store.resolveSibling(store.getFileName() + ".tmp");
        try {
            try (var output = Files.newOutputStream(temp)) {
                props.store(output, "Minecraft Friend player profile");
            }
            Files.move(temp, store, StandardCopyOption.REPLACE_EXISTING, StandardCopyOption.ATOMIC_MOVE);
        } catch (IOException e) {
            LOG.error("Could not save companion profile", e);
        }
    }

    private void join() {
        var players = server.getPlayerList();
        if (players.getPlayerByName(NAME) != null) return;
        var first = players.getPlayers().stream().filter(player -> !(player instanceof EntityPlayerMPFake)
            && player.isAlive() && !player.isSpectator() && player.level() == server.overworld()
            && (allowedOwner.isEmpty() || allowedOwner.equalsIgnoreCase(player.getGameProfile().name()))).findFirst().orElse(null);
        if (identity == null && first == null) return;
        if (identity == null) {
            identity = playerId(first.getUUID().toString());
            saveIdentity();
        }
        var profile = new GameProfile(identity, NAME);
        var actor = EntityPlayerMPFake.respawnFake(server, server.overworld(), profile, ClientInformation.createDefault());
        try (var reporter = new ProblemReporter.ScopedCollector(actor.problemPath(), LOG)) {
            var saved = players.loadPlayerData(actor.nameAndId());
            if (saved.isPresent()) {
                var input = TagValueInput.create(reporter, server.registryAccess(), saved.get());
                actor.setServerLevel(input.read("Dimension", Level.RESOURCE_KEY_CODEC).map(server::getLevel).orElse(server.overworld()));
                actor.load(input);
            } else {
                var feet = first == null ? actor.findRespawnPositionAndUseSpawnBlock(false,
                    net.minecraft.world.level.portal.TeleportTransition.DO_NOTHING).position()
                    : CompanionSpawn.initialPosition(first, actor);
                actor.snapTo(feet.x, feet.y, feet.z, 0, 0);
            }
        }
        players.placeNewPlayer(new FakeClientConnection(PacketFlow.SERVERBOUND), actor, CommonListenerCookie.createInitial(profile, false));
        attach(actor);
        if (actor.isDeadOrDying()) respawnAt = ticks + 1;
        else if (!server.isHardcore() || !actor.isSpectator()) actor.setGameMode(GameType.SURVIVAL);
        event("spawn", dimension);
    }

    private void attach(ServerPlayer actor) {
        pilot = new PlayerPilot(actor);
        skills = new SurvivalSkills(pilot);
        dimension = WorldView.dimension(actor);
    }

    boolean manages(ServerPlayer player) {
        return pilot != null && pilot.player == player;
    }

    void playerEvent(String kind, ServerPlayer player) {
        if (!(player instanceof EntityPlayerMPFake)) event(kind, player.getGameProfile().name());
    }

    void hurt(DamageSource damage) {
        if (damage.getEntity() instanceof ServerPlayer attacker) {
            event("pvp", attacker.getGameProfile().name());
        } else {
            event("hurt", damage.getMsgId());
        }
    }

    boolean respawnAfterDeath(ServerPlayer actor) {
        if (!manages(actor)) return false;
        event("death", dimension);
        complete("died");
        respawnAt = ticks + (actor.level().getGameRules().get(GameRules.IMMEDIATE_RESPAWN) ? 1 : 20);
        return true;
    }

    void tick() {
        ticks++;
        if (respawnAt != 0 && ticks >= respawnAt && pilot != null) {
            respawnAt = 0;
            var actor = pilot.player;
            actor.connection.handleClientCommand(new ServerboundClientCommandPacket(ServerboundClientCommandPacket.Action.PERFORM_RESPAWN));
            attach(actor.connection.player);
            event("respawn", dimension);
            return;
        }
        if (pilot == null || pilot.player.isRemoved()) {
            if (ticks % 20 == 0) join();
            return;
        }
        var actor = pilot.player;
        if (!ready()) return;
        if (!dimension.equals(WorldView.dimension(actor))) {
            boolean portal = busy && skills.isPortal();
            complete(portal ? "ok:changed dimension" : "dimension changed");
            attach(actor);
            event("dimension", dimension);
        }
        if (!busy) return;
        if (ticks >= actionExpiry) {
            complete("timed out");
            return;
        }
        try {
            pilot.tick();
            String result = skills.tick();
            if (result != null) complete(result);
        } catch (RuntimeException e) {
            LOG.warn("Companion action failed", e);
            complete("interaction failed");
        }
    }

    private boolean ready() {
        return pilot != null && !pilot.player.isRemoved() && pilot.player.isAlive() &&
            pilot.player.gameMode.getGameModeForPlayer() == GameType.SURVIVAL;
    }

    private void event(String kind, String subject) {
        if (events.size() == 10) events.removeFirst();
        events.addLast(new Event(++serial, kind, subject));
    }

    private void complete(String result) {
        if (skills != null) skills.stop();
        if (busy) outcome = result;
        busy = false;
    }

    String command(String operation, String payload) {
        switch (operation) {
            case "sense":
                var view = WorldView.base(epoch, ready(), busy, actionId, outcome, List.copyOf(events));
                if (ready()) skills.observe(view);
                view.listeners = (int) server.getPlayerList().getPlayers().stream()
                    .filter(player -> !(player instanceof EntityPlayerMPFake)).count();
                String response = JSON.toJson(view);
                // Minecraft RCON splits large replies into several packets. Keep this one atomic.
                while (response.getBytes(StandardCharsets.UTF_8).length > 3400 && view.trim()) {
                    response = JSON.toJson(view);
                }
                return "FRIEND " + response;
            case "cancel":
                complete("cancelled");
                return "FRIEND cancelled";
            case "act":
                if (!ready()) return "FRIEND_ERROR player is unavailable";
                if (payload.length() > 1400) return "FRIEND_ERROR action exceeds size limit";
                Request request;
                try {
                    var bytes = Base64.getUrlDecoder().decode(payload);
                    request = JSON.fromJson(new String(bytes, StandardCharsets.UTF_8), Request.class);
                } catch (IllegalArgumentException | com.google.gson.JsonParseException e) {
                    return "FRIEND_ERROR malformed action";
                }
                if (request == null || !epoch.equals(request.epoch()) || request.id() == null ||
                        !request.id().matches("[0-9]{1,20}") || !SurvivalSkills.valid(request.action())) {
                    return "FRIEND_ERROR invalid action or stale session";
                }
                if (request.id().equals(actionId)) return "FRIEND accepted";
                if (busy) return "FRIEND_ERROR player is already acting";
                actionId = request.id();
                outcome = "";
                actionExpiry = ticks + 500;
                skills.start(request.action());
                busy = true;
                return "FRIEND accepted";
            default:
                return "FRIEND_ERROR unsupported operation";
        }
    }
}
