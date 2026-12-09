const assert = require('node:assert/strict');
const { once } = require('node:events');
const { setTimeout: delay } = require('node:timers/promises');
const { createBot } = require('mineflayer');

const friend = process.env.MINECRAFT_BOT || 'MinecraftFriend';
const player = process.env.SMOKE_PLAYER || 'FriendSmokeTest';
const timeout = AbortSignal.timeout(30_000);
const visitor = createBot({
    host: '127.0.0.1',
    port: Number(process.env.MINECRAFT_PORT || 25565),
    version: '1.21.11',
    username: player,
    auth: 'offline',
});

async function ask(message, expected) {
    timeout.throwIfAborted();
    const reply = new Promise((resolve, reject) => {
        const cleanup = () => {
            visitor.off('chat', onChat);
            timeout.removeEventListener('abort', onTimeout);
        };
        const onChat = (username, content) => {
            if (username === friend && expected.test(content)) {
                cleanup();
                resolve(content);
            }
        };
        const onTimeout = () => {
            cleanup();
            reject(new Error(`Timed out waiting for ${expected} after sending ${message}`));
        };
        visitor.on('chat', onChat);
        timeout.addEventListener('abort', onTimeout, { once: true });
        visitor.chat(message);
    });
    console.log(`${message} -> ${await reply}`);
}

async function run() {
    await once(visitor, 'spawn', { signal: timeout });
    while (!visitor.players[friend]?.entity) {
        await delay(100, undefined, { signal: timeout });
    }
    await ask('friend status', /^Idle \| health \d+\/20 \| /);

    const companion = visitor.players[friend].entity;
    const startY = companion.position.y;
    let peakY = startY;
    const trackJump = (entity) => {
        if (entity.id === companion.id) peakY = Math.max(peakY, entity.position.y);
    };
    visitor.on('entityMoved', trackJump);
    try {
        await ask('friend jump', /^Jumping\.$/);
        await delay(1100, undefined, { signal: timeout });
        assert.ok(peakY - startY >= 0.7, 'the companion rose into the air after the jump command');
        console.log(`Observed jump height: ${(peakY - startY).toFixed(2)} blocks`);
    } finally {
        visitor.off('entityMoved', trackJump);
    }

    await ask('friend follow me', new RegExp(`^Following ${player}\\.$`));
    await ask('friend status', new RegExp(`^Following ${player} \\| health`));
    await ask('friend stop', /^Stopped\.$/);
    await ask('friend status', /^Idle \| health \d+\/20 \| /);
    assert.ok(visitor.players[friend], 'companion remained connected alongside the visitor');
    console.log('PASS: Paper accepted both clients and the companion handled status, jump, follow, and stop.');
}

run().catch((error) => {
    console.error(error);
    process.exitCode = 1;
}).finally(() => visitor.quit());
