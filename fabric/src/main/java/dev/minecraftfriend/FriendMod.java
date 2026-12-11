package dev.minecraftfriend;

import net.minecraft.commands.arguments.StringArgument;
import net.fabricmc.api.ModInitializer;
import net.fabricmc.fabric.api.command.v2.CommandRegistrationCallback;
import net.fabricmc.fabric.api.entity.event.v1.ServerLivingEntityEvents;
import net.fabricmc.fabric.api.event.lifecycle.v1.ServerLifecycleEvents;
import net.fabricmc.fabric.api.event.lifecycle.v1.ServerTickEvents;
import net.fabricmc.fabric.api.networking.v1.ServerPlayConnectionEvents;
import net.minecraft.commands.CommandPermissionLevels;
import net.minecraft.commands.CommandSourceStack;
import net.minecraft.commands.Commands;
import net.minecraft.network.chat.Component;
import net.minecraft.server.level.ServerPlayer;

public final class FriendMod implements ModInitializer {
    private static CompanionGoals session;

    public static boolean manages(ServerPlayer player) {
        return session != null && session.manages(player);
    }

    public static boolean respawnAfterDeath(ServerPlayer player) {
        return session != null && session.respawnAfterDeath(player);
    }

    @Override
    public void onInitialize() {
        ServerLifecycleEvents.SERVER_STARTED.register(server -> session = new CompanionGoals(server));
        ServerLifecycleEvents.SERVER_STOPPED.register(server -> session = null);
        ServerTickEvents.END_SERVER_TICK.register(server -> {
            if (session != null) session.tick();
        });
        ServerPlayConnectionEvents.JOIN.register((listener, sender, server) -> {
            if (session != null) session.playerEvent("joined", listener.getPlayer());
        });
        ServerPlayConnectionEvents.DISCONNECT.register((listener, server) -> {
            if (session != null) session.playerEvent("left", listener.getPlayer());
        });
        ServerLivingEntityEvents.AFTER_DAMAGE.register((entity, damage, base, taken, blocked) -> {
            if (session != null && !blocked && taken > 0 && entity instanceof ServerPlayer player && manages(player)) {
                session.hurt(damage);
            }
        });
        CommandRegistrationCallback.EVENT.register((dispatcher, registries, selection) ->
            dispatcher.register(Commands.literal("mfriend")
                .requires(Commands.hasPermission(CommandPermissionLevels.LEVEL_OWNERS))
                .then(Commands.literal("sense").executes(context -> reply(context.getSource(), "sense", "")))
                .then(Commands.literal("cancel").executes(context -> reply(context.getSource(), "cancel", "")))
                .then(Commands.literal("act")
                    .then(Commands.argument("action", StringArgument.word())
                        .executes(context -> reply(context.getSource(), "act", StringArgument.getString(context, "action")))))));
    }

    private int reply(CommandSourceStack source, String operation, String payload) {
        if (source.getEntity() != null) return 0;
        String result = session == null ? "FRIEND_ERROR world is starting" : session.command(operation, payload);
        source.sendSuccess(() -> Component.literal(result), false);
        return 1;
    }
}
