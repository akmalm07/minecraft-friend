import { join } from 'node:path';
import * as grpc from '@grpc/grpc-js';
import { loadSync } from '@grpc/proto-loader';
import { createBot, type Bot } from 'mineflayer';
import { goals, Movements, pathfinder } from 'mineflayer-pathfinder';
import type { ProtoGrpcType } from './generated/adapter';
import type { Action__Output } from './generated/minecraft/v1/Action';

const { minecraft } = grpc.loadPackageDefinition(loadSync(
    join(__dirname, '../../../proto/minecraft/v1/adapter.proto'),
    { enums: String, oneofs: true },
)) as unknown as ProtoGrpcType;

const rpc = new minecraft.v1.MinecraftAdapter(required('FRIEND_RPC_ADDRESS'), grpc.credentials.createInsecure());
const metadata = new grpc.Metadata();
metadata.set('adapter-token', required('FRIEND_RPC_TOKEN'));
const stream = rpc.connect(metadata);

const options = {
    host: required('FRIEND_MC_HOST'),
    port: Number(required('FRIEND_MC_PORT')),
    version: required('FRIEND_MC_VERSION'),
    username: required('FRIEND_MC_BOT'),
    auth: 'offline' as const,
};

let bot: Bot | undefined;
let retry: NodeJS.Timeout | undefined;
let shuttingDown = false;
let spawned = false;
let following: string | undefined;

function required(name: string): string {
    const value = process.env[name];
    if (!value) throw new Error(`Missing ${name}. Start the adapter through the Go launcher.`);
    return value;
}

function connectToMinecraft(): void {
    const connection = createBot(options);
    bot = connection;
    connection.loadPlugin(pathfinder);
    let disconnectReason = 'Connection closed';

    connection.on('spawn', () => {
        const movements = new Movements(connection);
        movements.canDig = false;
        movements.allow1by1towers = false;
        movements.scafoldingBlocks = [];
        connection.pathfinder.setMovements(movements);
        following = undefined;
        spawned = true;
        stream.write({ ready: { username: connection.username, version: connection.version } });
    });
    connection.on('chat', (player, message) => {
        if (spawned && !shuttingDown && player !== connection.username) {
            stream.write({ chat: { player, message } });
        }
    });
    connection.on('playerLeft', (player) => {
        if (player.username === following) {
            connection.pathfinder.setGoal(null);
            following = undefined;
        }
    });
    connection.on('kicked', (reason) => { disconnectReason = String(reason); });
    connection.on('error', (error) => { disconnectReason = error.message; });
    connection.once('end', () => {
        bot = undefined;
        spawned = false;
        following = undefined;
        if (shuttingDown) return;
        stream.write({ disconnected: { reason: disconnectReason.slice(0, 300) } });
        retry = setTimeout(connectToMinecraft, 5000);
    });
}

stream.on('data', (action: Action__Output) => {
    if (!bot || !spawned || shuttingDown) return;

    switch (action.kind) {
        case 'FOLLOW': {
            const entity = bot.players[action.player ?? '']?.entity;
            if (!entity) {
                bot.chat('Move closer so I can see you.');
                return;
            }
            bot.pathfinder.setGoal(new goals.GoalFollow(entity, 3), true);
            following = action.player;
            bot.chat(`Following ${following}.`);
            break;
        }
        case 'STOP':
            bot.pathfinder.setGoal(null);
            following = undefined;
            bot.chat('Stopped.');
            break;
        case 'JUMP': {
            if (!bot.entity.onGround) {
                bot.chat('I need to be on the ground to jump.');
                break;
            }
            // Mineflayer queues the key press for the next physics tick. Preserve Pathfinder's control state.
            const jumpHeld = bot.getControlState('jump');
            bot.setControlState('jump', true);
            bot.setControlState('jump', jumpHeld);
            bot.chat('Jumping.');
            break;
        }
        case 'STATUS': {
            const { x, y, z } = bot.entity.position;
            const activity = following ? `Following ${following}` : 'Idle';
            bot.chat(`${activity} | health ${Math.round(bot.health)}/20 | ${Math.floor(x)}, ${Math.floor(y)}, ${Math.floor(z)}`);
            break;
        }
        case 'HELP':
            bot.chat('Try friend follow me, friend jump, friend stop, or friend status.');
            break;
    }
});

function shutdown(exitCode: number): void {
    if (shuttingDown) return;
    shuttingDown = true;
    process.exitCode = exitCode;
    clearTimeout(retry);
    bot?.quit();
    rpc.close();
    setTimeout(() => process.exit(exitCode), 1000).unref();
}

stream.on('error', (error: Error) => {
    if (!shuttingDown) console.error(`Adapter stream closed: ${error.message}`);
    shutdown(1);
});
stream.on('end', () => shutdown(0));
process.on('SIGINT', () => shutdown(0));
process.on('SIGTERM', () => shutdown(0));

connectToMinecraft();
