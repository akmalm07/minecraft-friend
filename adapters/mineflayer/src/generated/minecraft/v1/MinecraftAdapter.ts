// Original file: proto/minecraft/v1/adapter.proto

import type * as grpc from '@grpc/grpc-js'
import type { MethodDefinition } from '@grpc/proto-loader'
import type { Action as _minecraft_v1_Action, Action__Output as _minecraft_v1_Action__Output } from '../../minecraft/v1/Action';
import type { BotEvent as _minecraft_v1_BotEvent, BotEvent__Output as _minecraft_v1_BotEvent__Output } from '../../minecraft/v1/BotEvent';

export interface MinecraftAdapterClient extends grpc.Client {
  Connect(metadata: grpc.Metadata, options?: grpc.CallOptions): grpc.ClientDuplexStream<_minecraft_v1_BotEvent, _minecraft_v1_Action__Output>;
  Connect(options?: grpc.CallOptions): grpc.ClientDuplexStream<_minecraft_v1_BotEvent, _minecraft_v1_Action__Output>;
  connect(metadata: grpc.Metadata, options?: grpc.CallOptions): grpc.ClientDuplexStream<_minecraft_v1_BotEvent, _minecraft_v1_Action__Output>;
  connect(options?: grpc.CallOptions): grpc.ClientDuplexStream<_minecraft_v1_BotEvent, _minecraft_v1_Action__Output>;
  
}

export interface MinecraftAdapterHandlers extends grpc.UntypedServiceImplementation {
  Connect: grpc.handleBidiStreamingCall<_minecraft_v1_BotEvent__Output, _minecraft_v1_Action>;
  
}

export interface MinecraftAdapterDefinition extends grpc.ServiceDefinition {
  Connect: MethodDefinition<_minecraft_v1_BotEvent, _minecraft_v1_Action, _minecraft_v1_BotEvent__Output, _minecraft_v1_Action__Output>
}
