// Original file: proto/minecraft/v1/adapter.proto


// Original file: proto/minecraft/v1/adapter.proto

export const _minecraft_v1_Action_Kind = {
  KIND_UNSPECIFIED: 'KIND_UNSPECIFIED',
  FOLLOW: 'FOLLOW',
  STOP: 'STOP',
  STATUS: 'STATUS',
  HELP: 'HELP',
  JUMP: 'JUMP',
} as const;

export type _minecraft_v1_Action_Kind =
  | 'KIND_UNSPECIFIED'
  | 0
  | 'FOLLOW'
  | 1
  | 'STOP'
  | 2
  | 'STATUS'
  | 3
  | 'HELP'
  | 4
  | 'JUMP'
  | 5

export type _minecraft_v1_Action_Kind__Output = typeof _minecraft_v1_Action_Kind[keyof typeof _minecraft_v1_Action_Kind]

export interface Action {
  'kind'?: (_minecraft_v1_Action_Kind);
  'player'?: (string);
}

export interface Action__Output {
  'kind'?: (_minecraft_v1_Action_Kind__Output);
  'player'?: (string);
}
