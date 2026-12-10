package dev.minecraftfriend;

import net.minecraft.core.BlockPos;
import net.minecraft.core.Direction;
import net.minecraft.network.chat.Component;
import net.minecraft.server.MinecraftServer;
import net.minecraft.server.level.ServerLevel;
import net.minecraft.server.level.ServerPlayer;
import net.minecraft.tags.BlockTags;
import net.minecraft.tags.ItemTags;
import net.minecraft.world.InteractionHand;
import net.minecraft.world.entity.EntitySpawnReason;
import net.minecraft.world.entity.EntityTypes;
import net.minecraft.world.entity.EquipmentSlot;
import net.minecraft.world.entity.monster.Monster;
import net.minecraft.world.entity.npc.villager.Villager;
import net.minecraft.world.item.ItemStack;
import net.minecraft.world.item.Items;
import net.minecraft.world.item.component.SwingAnimation;
import net.minecraft.world.level.ClipContext;
import net.minecraft.world.level.block.Block;
import net.minecraft.world.level.pathfinder.Path;
import net.minecraft.world.level.pathfinder.PathType;
import net.minecraft.world.level.storage.LevelResource;
import net.minecraft.world.phys.Vec3;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;

import java.io.IOException;
import java.nio.file.Files;
import java.nio.file.StandardCopyOption;
import java.util.ArrayList;
import java.util.Comparator;
import java.util.HashMap;
import java.util.Map;
import java.util.Properties;
import java.util.UUID;

final class CompanionGoals {
    private static final Logger LOG = LoggerFactory.getLogger("MinecraftFriend");
    private static final double WALK_SPEED = 0.75;
    private final MinecraftServer server;
    private final java.nio.file.Path store;
    private final Map<UUID, Goal> owners = new HashMap<>();
    private long ticks;

    private enum Mode { IDLE, FOLLOW, GUARD, GATHER, RETURN, DONE, BLOCKED }

    private static final class Goal {
        Mode mode = Mode.IDLE;
        UUID actor;
        BlockPos lastPosition;
        int requested;
        int delivered;
        boolean escort;
        long nextPath;
        long nextAttack;
        long lastProgress;
        BlockPos logTarget;
    }

    CompanionGoals(MinecraftServer server) {
        this.server = server;
        store = server.getWorldPath(LevelResource.ROOT).resolve("minecraft-friend-goals.properties");
        load();
    }

    String command(ServerPlayer owner, String action, int count) {
        Goal goal = owners.computeIfAbsent(owner.getUUID(), id -> new Goal());
        if (action.equals("status")) {
            Villager actor = find(owner, goal);
            String details = actor == null ? " unloaded" : " xyz=" + actor.blockPosition().toShortString() +
                " logs=" + logs(actor) + " swimming=" + actor.isInWater() + " health=" + actor.getHealth() +
                " near=" + closeTo(owner, actor, 3.0);
            return "FRIEND " + goal.mode.name().toLowerCase(java.util.Locale.ROOT) +
                " delivered=" + goal.delivered + " goal=" + goal.requested + details;
        }
        if (action.equals("stop")) {
            goal.mode = Mode.IDLE;
            goal.escort = false;
            Villager actor = find(owner, goal);
            if (actor != null) actor.getNavigation().stop();
            save();
            return "FRIEND idle";
        }
        if (owner.level() != server.overworld()) {
            return "FRIEND_ERROR this companion works in the Overworld";
        }
        Villager actor = ensure(owner, goal);
        if (actor == null) return "FRIEND_ERROR companion is still loading";
        if (action.equals("jump")) {
            actor.getJumpControl().jump();
            return "FRIEND jump";
        }
        goal.logTarget = null;
        actor.getNavigation().stop();
        goal.nextPath = 0;
        goal.lastProgress = ticks;
        goal.mode = switch (action) {
            case "gather" -> Mode.GATHER;
            case "guard" -> Mode.GUARD;
            default -> Mode.FOLLOW;
        };
        if (goal.mode == Mode.FOLLOW) goal.escort = true;
        goal.requested = count;
        goal.delivered = 0;
        save();
        return "FRIEND " + goal.mode.name().toLowerCase(java.util.Locale.ROOT);
    }

    private Villager find(ServerPlayer owner, Goal goal) {
        if (goal.actor == null || owner.level() != server.overworld()) return null;
        return server.overworld().getEntity(goal.actor) instanceof Villager actor && actor.isAlive() ? actor : null;
    }

    private Villager ensure(ServerPlayer owner, Goal goal) {
        Villager actor = find(owner, goal);
        if (actor != null) return actor;
        ServerLevel level = server.overworld();
        if (goal.actor != null) {
            if (goal.lastPosition != null) level.getChunkAt(goal.lastPosition);
            return find(owner, goal);
        }
        actor = EntityTypes.VILLAGER.create(level, EntitySpawnReason.COMMAND);
        if (actor == null) return null;
        actor.addTag(FriendMod.ACTOR_TAG);
        actor.setCustomName(Component.literal("MinecraftFriend"));
        actor.setCustomNameVisible(true);
        actor.setPersistenceRequired();
        actor.setPos(owner.getX(), owner.getY(), owner.getZ());
        actor.setItemSlot(EquipmentSlot.MAINHAND, new ItemStack(Items.WOODEN_AXE));
        if (!level.addFreshEntity(actor)) return null;
        goal.actor = actor.getUUID();
        goal.lastPosition = actor.blockPosition();
        save();
        return actor;
    }

    void tick() {
        ticks++;
        for (var entry : owners.entrySet()) {
            Goal goal = entry.getValue();
            ServerPlayer owner = server.getPlayerList().getPlayer(entry.getKey());
            if (owner == null || owner.level() != server.overworld()) {
                goal.lastProgress = ticks;
                continue;
            }
            if (goal.mode == Mode.IDLE || (goal.mode == Mode.DONE || goal.mode == Mode.BLOCKED) && !goal.escort) continue;
            Villager actor = find(owner, goal);
            if (actor == null && ticks % 40 == 0) actor = ensure(owner, goal);
            if (actor == null) continue;
            goal.lastPosition = actor.blockPosition();
            actor.getNavigation().setCanFloat(true);
            actor.setPathfindingMalus(PathType.WATER, 0);
            if (actor.isInWater()) actor.getJumpControl().jump();
            if (ticks < goal.nextPath) continue;
            goal.nextPath = ticks + 10;
            if (defend(owner, actor, goal)) {
                goal.lastProgress = ticks;
                continue;
            }
            switch (goal.mode) {
                case GATHER -> gather(owner, actor, goal);
                case RETURN -> deliver(owner, actor, goal);
                default -> follow(owner, actor, 3.0);
            }
        }
    }

    private void follow(ServerPlayer owner, Villager actor, double radius) {
        if (closeTo(owner, actor, radius)) {
            actor.getNavigation().stop();
            return;
        }
        if (!actor.getNavigation().moveTo(owner, WALK_SPEED) && actor.isInWater()) {
            actor.getMoveControl().setWantedPosition(owner.getX(), owner.getY(), owner.getZ(), WALK_SPEED);
        }
    }

    private static boolean closeTo(ServerPlayer owner, Villager actor, double radius) {
        return actor.distanceToSqr(owner) <= radius * radius && Math.abs(actor.getY() - owner.getY()) < 0.8;
    }

    private boolean defend(ServerPlayer owner, Villager actor, Goal goal) {
        ServerLevel level = server.overworld();
        Monster threat = level.getEntitiesOfClass(Monster.class, actor.getBoundingBox().inflate(7),
                mob -> mob.isAlive() && (mob.getTarget() == owner || mob.getTarget() == actor ||
                    (goal.mode == Mode.GUARD && mob.distanceToSqr(owner) <= 36)))
            .stream().min(Comparator.comparingDouble(actor::distanceToSqr)).orElse(null);
        if (threat == null) return false;
        if (actor.getHealth() <= 7) {
            Vec3 away = actor.position().subtract(threat.position()).multiply(1, 0, 1).normalize().scale(5);
            actor.getNavigation().moveTo(actor.getX() + away.x, actor.getY(), actor.getZ() + away.z, 1.1);
            return true;
        }
        if (actor.distanceToSqr(threat) > 6.25 || !actor.hasLineOfSight(threat)) {
            actor.getNavigation().moveTo(threat, 1.0);
            return true;
        }
        actor.getNavigation().stop();
        if (ticks >= goal.nextAttack) {
            actor.getLookControl().setLookAt(threat, 30, 30);
            actor.swing(InteractionHand.MAIN_HAND, SwingAnimation.DEFAULT);
            if (threat.hurtServer(level, level.damageSources().mobAttack(actor), actor.getMainHandItem().is(Items.WOODEN_AXE) ? 5 : 2)
                    && actor.getMainHandItem().is(Items.WOODEN_AXE)) {
                actor.getMainHandItem().hurtAndBreak(1, actor, EquipmentSlot.MAINHAND);
            }
            goal.nextAttack = ticks + 20;
        }
        return true;
    }

    private void gather(ServerPlayer owner, Villager actor, Goal goal) {
        if (logs(actor) >= goal.requested - goal.delivered) {
            goal.mode = Mode.RETURN;
            goal.lastProgress = ticks;
            save();
            return;
        }
        ServerLevel level = server.overworld();
        if (goal.logTarget != null && !level.getBlockState(goal.logTarget).is(BlockTags.LOGS)) goal.logTarget = null;
        if (ticks - goal.lastProgress > 500) {
            blocked(owner, actor, goal, "I couldn’t reach enough natural logs. Move closer to trees and ask again.");
            return;
        }
        if (goal.logTarget == null || actor.getNavigation().isStuck() ||
                actor.getNavigation().isDone() && !canChop(level, actor, actor.position(), goal.logTarget)) {
            goal.logTarget = pickLog(level, actor);
        }
        BlockPos log = goal.logTarget;
        if (log == null) {
            goal.nextPath = ticks + 40;
            return;
        }
        if (!canChop(level, actor, actor.position(), log)) return;
        actor.getNavigation().stop();
        actor.getLookControl().setLookAt(log.getX() + 0.5, log.getY() + 0.5, log.getZ() + 0.5);
        actor.swing(InteractionHand.MAIN_HAND, SwingAnimation.DEFAULT);
        var drops = Block.getDrops(level.getBlockState(log), level, log, level.getBlockEntity(log), actor, actor.getMainHandItem());
        if (drops.isEmpty() || !actor.getInventory().canAddItem(drops.getFirst())) {
            blocked(owner, actor, goal, "My inventory is full or that log won’t drop an item.");
            return;
        }
        if (!level.destroyBlock(log, false, actor, 128)) return;
        if (actor.getMainHandItem().is(Items.WOODEN_AXE)) {
            actor.getMainHandItem().hurtAndBreak(1, actor, EquipmentSlot.MAINHAND);
        }
        for (ItemStack stack : drops) {
            ItemStack remaining = actor.getInventory().addItem(stack);
            if (!remaining.isEmpty()) Block.popResource(level, log, remaining);
        }
        goal.logTarget = null;
        goal.lastProgress = ticks;
        goal.nextPath = ticks + 20;
    }

    private BlockPos pickLog(ServerLevel level, Villager actor) {
        BlockPos center = actor.blockPosition();
        var nearby = new ArrayList<BlockPos>();
        for (BlockPos pos : BlockPos.betweenClosed(center.offset(-12, -3, -12), center.offset(12, 5, 12))) {
            if (level.hasChunkAt(pos) && level.getBlockState(pos).is(BlockTags.LOGS) && hasLeaves(level, pos)) {
                nearby.add(pos.immutable());
            }
        }
        nearby.sort(Comparator.comparingDouble(pos -> actor.position().distanceToSqr(Vec3.atCenterOf(pos))));
        for (BlockPos pos : nearby.subList(0, Math.min(16, nearby.size()))) {
            if (canChop(level, actor, actor.position(), pos)) return pos;
            var footholds = new ArrayList<BlockPos>();
            for (BlockPos stand : BlockPos.betweenClosed(pos.offset(-2, -3, -2), pos.offset(2, 1, 2))) {
                BlockPos below = stand.below();
                if (level.hasChunkAt(stand) && level.getBlockState(below).isFaceSturdy(level, below, Direction.UP) &&
                        level.getBlockState(stand).getCollisionShape(level, stand).isEmpty() &&
                        level.getBlockState(stand.above()).getCollisionShape(level, stand.above()).isEmpty() &&
                        canChop(level, actor, Vec3.atBottomCenterOf(stand), pos)) {
                    footholds.add(stand.immutable());
                }
            }
            footholds.sort(Comparator.comparingDouble(stand -> actor.position().distanceToSqr(Vec3.atBottomCenterOf(stand))));
            for (BlockPos stand : footholds.subList(0, Math.min(4, footholds.size()))) {
                Path path = actor.getNavigation().createPath(stand, 0);
                if (path != null && path.canReach() && actor.getNavigation().moveTo(path, WALK_SPEED)) return pos;
            }
        }
        return null;
    }

    private static boolean canChop(ServerLevel level, Villager actor, Vec3 feet, BlockPos log) {
        Vec3 eye = feet.add(0, actor.getEyeHeight(), 0);
        Vec3 target = Vec3.atCenterOf(log);
        return feet.distanceToSqr(target) <= 10 && level.clip(new ClipContext(eye, target,
            ClipContext.Block.COLLIDER, ClipContext.Fluid.NONE, actor)).getBlockPos().equals(log);
    }

    private static boolean hasLeaves(ServerLevel level, BlockPos log) {
        for (BlockPos pos : BlockPos.betweenClosed(log.offset(-2, 0, -2), log.offset(2, 6, 2))) {
            if (level.hasChunkAt(pos) && level.getBlockState(pos).is(BlockTags.LEAVES)) return true;
        }
        return false;
    }

    private void deliver(ServerPlayer owner, Villager actor, Goal goal) {
        if (actor.distanceToSqr(owner) > 9) {
            if (ticks - goal.lastProgress > 500) {
                blocked(owner, actor, goal, "I have the logs, but I can’t find a route back to you.");
            } else {
                follow(owner, actor, 2.5);
            }
            return;
        }
        actor.getNavigation().stop();
        for (int i = 0; i < actor.getInventory().getContainerSize() && goal.delivered < goal.requested; i++) {
            ItemStack stack = actor.getInventory().getItem(i);
            if (!stack.is(ItemTags.LOGS)) continue;
            int count = Math.min(stack.getCount(), goal.requested - goal.delivered);
            ItemStack delivery = actor.getInventory().removeItem(i, count);
            owner.getInventory().add(delivery);
            goal.delivered += count - delivery.getCount();
            if (!delivery.isEmpty()) {
                actor.getInventory().addItem(delivery);
                blocked(owner, actor, goal, "Your inventory is full. I’m holding the remaining logs.");
                return;
            }
        }
        if (goal.delivered >= goal.requested) {
            goal.mode = Mode.DONE;
            tell(owner, "I brought you " + goal.delivered + " logs.");
            save();
        } else {
            goal.mode = Mode.GATHER;
            goal.lastProgress = ticks;
            save();
        }
    }

    private static int logs(Villager actor) {
        int count = 0;
        for (int i = 0; i < actor.getInventory().getContainerSize(); i++) {
            ItemStack stack = actor.getInventory().getItem(i);
            if (stack.is(ItemTags.LOGS)) count += stack.getCount();
        }
        return count;
    }

    private void blocked(ServerPlayer owner, Villager actor, Goal goal, String reason) {
        actor.getNavigation().stop();
        goal.mode = Mode.BLOCKED;
        tell(owner, reason);
        save();
    }

    private static void tell(ServerPlayer owner, String message) {
        owner.sendSystemMessage(Component.literal("[MinecraftFriend] " + message));
    }

    void lostActor(Villager actor) {
        for (var entry : owners.entrySet()) {
            Goal goal = entry.getValue();
            if (!actor.getUUID().equals(goal.actor)) continue;
            goal.actor = null;
            goal.mode = Mode.BLOCKED;
            goal.escort = false;
            ServerPlayer owner = server.getPlayerList().getPlayer(entry.getKey());
            if (owner != null) tell(owner, "I died. Ask me to come when you’re ready.");
        }
        save();
    }

    private void load() {
        if (!Files.isRegularFile(store)) return;
        var props = new Properties();
        try (var input = Files.newInputStream(store)) {
            props.load(input);
            for (String key : props.stringPropertyNames()) {
                try {
                    String[] fields = props.getProperty(key).split(",", -1);
                    Goal goal = new Goal();
                    goal.mode = Mode.valueOf(fields[0]);
                    goal.actor = fields[1].isEmpty() ? null : UUID.fromString(fields[1]);
                    goal.requested = Integer.parseInt(fields[2]);
                    goal.delivered = Integer.parseInt(fields[3]);
                    if (fields.length >= 7 && !fields[4].isEmpty()) goal.lastPosition = new BlockPos(Integer.parseInt(fields[4]),
                        Integer.parseInt(fields[5]), Integer.parseInt(fields[6]));
                    goal.escort = fields.length >= 8 ? Boolean.parseBoolean(fields[7]) : goal.mode == Mode.FOLLOW;
                    owners.put(UUID.fromString(key), goal);
                } catch (IllegalArgumentException | IndexOutOfBoundsException err) {
                    LOG.warn("Ignoring a malformed companion goal.");
                }
            }
        } catch (IOException e) {
            LOG.error("Could not read companion goals.", e);
        }
    }

    void save() {
        var props = new Properties();
        owners.forEach((id, goal) -> {
            String value = goal.mode + "," + (goal.actor == null ? "" : goal.actor) + "," + goal.requested + "," + goal.delivered;
            BlockPos pos = goal.lastPosition;
            value += pos == null ? ",,," : "," + pos.getX() + "," + pos.getY() + "," + pos.getZ();
            props.setProperty(id.toString(), value + "," + goal.escort);
        });
        var temp = store.resolveSibling(store.getFileName() + ".tmp");
        try {
            try (var output = Files.newOutputStream(temp)) {
                props.store(output, "Minecraft Friend");
            }
            Files.move(temp, store, StandardCopyOption.REPLACE_EXISTING, StandardCopyOption.ATOMIC_MOVE);
        } catch (IOException e) {
            LOG.error("Could not save companion goals.", e);
        }
    }
}
