package dev.minecraftfriend.mixin;

import dev.minecraftfriend.FriendMod;

import net.minecraft.server.level.ServerLevel;
import net.minecraft.world.entity.npc.villager.Villager;
import org.spongepowered.asm.mixin.Mixin;
import org.spongepowered.asm.mixin.injection.At;
import org.spongepowered.asm.mixin.injection.Inject;
import org.spongepowered.asm.mixin.injection.callback.CallbackInfo;

@Mixin(Villager.class)
abstract class VillagerBrainMixin {
    @Inject(method = "customServerAiStep", at = @At("HEAD"), cancellable = true)
    private void minecraftFriend$useCompanionGoals(ServerLevel level, CallbackInfo info) {
        Villager villager = (Villager) (Object) this;
        if (villager.entityTags().contains(FriendMod.ACTOR_TAG)) {
            info.cancel();
        }
    }
}
