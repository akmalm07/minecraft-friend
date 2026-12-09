// Original file: proto/minecraft/v1/adapter.proto

import type { Ready as _minecraft_v1_Ready, Ready__Output as _minecraft_v1_Ready__Output } from '../../minecraft/v1/Ready';
import type { Chat as _minecraft_v1_Chat, Chat__Output as _minecraft_v1_Chat__Output } from '../../minecraft/v1/Chat';
import type { Disconnected as _minecraft_v1_Disconnected, Disconnected__Output as _minecraft_v1_Disconnected__Output } from '../../minecraft/v1/Disconnected';

export interface BotEvent {
  'ready'?: (_minecraft_v1_Ready | null);
  'chat'?: (_minecraft_v1_Chat | null);
  'disconnected'?: (_minecraft_v1_Disconnected | null);
  'event'?: "ready"|"chat"|"disconnected";
}

export interface BotEvent__Output {
  'ready'?: (_minecraft_v1_Ready__Output);
  'chat'?: (_minecraft_v1_Chat__Output);
  'disconnected'?: (_minecraft_v1_Disconnected__Output);
  'event'?: "ready"|"chat"|"disconnected";
}
