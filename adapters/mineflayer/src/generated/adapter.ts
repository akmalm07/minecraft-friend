import type * as grpc from '@grpc/grpc-js';
import type { MessageTypeDefinition } from '@grpc/proto-loader';

import type { Action as _minecraft_v1_Action, Action__Output as _minecraft_v1_Action__Output } from './minecraft/v1/Action';
import type { BotEvent as _minecraft_v1_BotEvent, BotEvent__Output as _minecraft_v1_BotEvent__Output } from './minecraft/v1/BotEvent';
import type { Chat as _minecraft_v1_Chat, Chat__Output as _minecraft_v1_Chat__Output } from './minecraft/v1/Chat';
import type { Disconnected as _minecraft_v1_Disconnected, Disconnected__Output as _minecraft_v1_Disconnected__Output } from './minecraft/v1/Disconnected';
import type { MinecraftAdapterClient as _minecraft_v1_MinecraftAdapterClient, MinecraftAdapterDefinition as _minecraft_v1_MinecraftAdapterDefinition } from './minecraft/v1/MinecraftAdapter';
import type { Ready as _minecraft_v1_Ready, Ready__Output as _minecraft_v1_Ready__Output } from './minecraft/v1/Ready';

type SubtypeConstructor<Constructor extends new (...args: any) => any, Subtype> = {
  new(...args: ConstructorParameters<Constructor>): Subtype;
};

export interface ProtoGrpcType {
  minecraft: {
    v1: {
      Action: MessageTypeDefinition<_minecraft_v1_Action, _minecraft_v1_Action__Output>
      BotEvent: MessageTypeDefinition<_minecraft_v1_BotEvent, _minecraft_v1_BotEvent__Output>
      Chat: MessageTypeDefinition<_minecraft_v1_Chat, _minecraft_v1_Chat__Output>
      Disconnected: MessageTypeDefinition<_minecraft_v1_Disconnected, _minecraft_v1_Disconnected__Output>
      MinecraftAdapter: SubtypeConstructor<typeof grpc.Client, _minecraft_v1_MinecraftAdapterClient> & { service: _minecraft_v1_MinecraftAdapterDefinition }
      Ready: MessageTypeDefinition<_minecraft_v1_Ready, _minecraft_v1_Ready__Output>
    }
  }
}

