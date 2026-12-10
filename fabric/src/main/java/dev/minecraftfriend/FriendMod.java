package dev.minecraftfriend;

import com.mojang.brigadier.context.CommandContext;
import net.fabricmc.api.ModInitializer;
import net.fabricmc.fabric.api.command.v2.CommandRegistrationCallback;
import net.fabricmc.fabric.api.event.lifecycle.v1.ServerLifecycleEvents;
import net.fabricmc.fabric.api.event.lifecycle.v1.ServerTickEvents;
import net.fabricmc.fabric.api.entity.event.v1.ServerLivingEntityEvents;
import net.minecraft.commands.CommandPermissionLevels;
import net.minecraft.commands.CommandSourceStack;
import net.minecraft.commands.Commands;
import net.minecraft.commands.arguments.IntegerArgument;
import net.minecraft.commands.arguments.StringArgument;
import net.minecraft.network.chat.Component;
import net.minecraft.server.level.ServerPlayer;
import net.minecraft.world.entity.npc.villager.Villager;

public final class FriendMod implements ModInitializer {
    public static final String ACTOR_TAG = "minecraft_friend_actor";
    private CompanionGoals goals;

    @Override
    public void onInitialize() {
        ServerLifecycleEvents.SERVER_STARTED.register(server -> goals = new CompanionGoals(server));
        ServerLifecycleEvents.SERVER_STOPPING.register(server -> {
            if (goals != null) goals.save();
        });
        ServerTickEvents.END_SERVER_TICK.register(server -> {
            if (goals != null) goals.tick();
        });
        ServerLivingEntityEvents.AFTER_DEATH.register((entity, damage) -> {
            if (goals != null && entity instanceof Villager villager && villager.entityTags().contains(ACTOR_TAG)) {
                goals.lostActor(villager);
            }
        });
        CommandRegistrationCallback.EVENT.register((dispatcher, registries, selection) -> {
            var player = Commands.argument("owner", StringArgument.word());
            for (String action : new String[]{"follow", "come", "jump", "guard", "stop", "status"}) {
                player.then(Commands.literal(action).executes(context -> command(context, action, 0)));
            }
            player.then(Commands.literal("gather")
                .then(Commands.argument("count", IntegerArgument.integer(1, 32))
                    .executes(context -> command(context, "gather", IntegerArgument.getInteger(context, "count")))));
            dispatcher.register(Commands.literal("mfriend")
                .requires(Commands.hasPermission(CommandPermissionLevels.LEVEL_OWNERS))
                .then(player));
        });
    }

    private int command(CommandContext<CommandSourceStack> context, String action, int count) {
        var source = context.getSource();
        if (source.getEntity() != null) {
            source.sendFailure(Component.literal("FRIEND_ERROR use Minecraft chat to talk to the companion"));
            return 0;
        }
        ServerPlayer owner = source.getServer().getPlayerList().getPlayerByName(StringArgument.getString(context, "owner"));
        if (owner == null || goals == null) {
            source.sendFailure(Component.literal("FRIEND_ERROR player is offline or the world is starting"));
            return 0;
        }
        String result = goals.command(owner, action, count);
        source.sendSuccess(() -> Component.literal(result), false);
        return 1;
    }
}
