const assert = require("node:assert/strict");
const fs = require("node:fs");
const path = require("node:path");
const test = require("node:test");
const vm = require("node:vm");

const script = fs.readFileSync(path.join(__dirname, "../static/gomeboycolor/js/audio.js"), "utf8");

function setup() {
    const document = new EventTarget();
    document.hidden = false;
    const button = new EventTarget();
    button.hidden = true;
    const timers = new Map();
    let time = 0;

    class AudioContext extends EventTarget {
        state = "running";
        currentTime = 1;
        resumes = 0;
        sources = [];

        changeState(state) {
            this.state = state;
            this.dispatchEvent(new Event("statechange"));
        }

        resume() {
            this.resumes++;
            return Promise.resolve();
        }

        close() {
            this.changeState("closed");
            return Promise.resolve();
        }

        createBuffer() {
            return {length: 1, duration: 1 / 48000, getChannelData: () => new Float32Array(1)};
        }

        createBufferSource() {
            const source = Object.assign(new EventTarget(), {
                playbackRate: {},
                start(time) { this.startTime = time; },
                stop() { this.stopped = true; },
                connect() {},
                disconnect() {}
            });
            this.sources.push(source);
            return source;
        }
    }

    const GameAudio = vm.runInNewContext(script + "\nGameAudio;", {
        window: {AudioContext},
        document,
        performance: {timeOrigin: 1000, now: () => time},
        setTimeout(callback) {
            const id = Symbol();
            timers.set(id, callback);
            return id;
        },
        clearTimeout: id => timers.delete(id)
    });

    return {
        audio: new GameAudio(button),
        button,
        visibility(hidden) {
            time += 100;
            document.hidden = hidden;
            document.dispatchEvent(new Event("visibilitychange"));
        },
        checkClock() {
            for (const [id, callback] of timers) {
                timers.delete(id);
                callback();
            }
        }
    };
}

test("repeated interruptions discard scheduled and queued PCM while keeping the same session", () => {
    const {audio, button, visibility} = setup();
    audio.open();
    audio.configure([48000, 1]);
    const context = audio.context;
    const pcm = new Uint8Array(4);

    for (let cycle = 0; cycle < 2; cycle++) {
        const capturedAt = 1001 + 200 * cycle;
        audio.play(pcm, capturedAt);
        const source = context.sources.at(-1);
        assert.equal(source.startTime, 1.04);

        visibility(true);
        assert.equal(source.stopped, true);
        context.changeState("interrupted");
        audio.play(pcm, capturedAt + 199);
        assert.equal(context.sources.length, cycle + 1);

        visibility(false);
        assert.equal(context.resumes, cycle + 1);
        assert.equal(button.hidden, false);
        context.changeState("running");
        assert.equal(button.hidden, true);
        audio.play(pcm, capturedAt + 199 - 1);
        assert.equal(context.sources.length, cycle + 1);
    }
    audio.play(pcm, 1401);
    assert.equal(context.sources.length, 3);
    assert.equal(audio.context, context);
});

test("a click replaces an interrupted context with a pending retry", () => {
    const {audio, button, visibility} = setup();
    audio.open();
    audio.configure([48000, 1]);
    const interrupted = audio.context;
    interrupted.resume = () => new Promise(() => {});
    visibility(true);
    interrupted.changeState("interrupted");
    visibility(false);
    assert.equal(button.hidden, false);

    button.dispatchEvent(new Event("click"));
    assert.equal(interrupted.state, "closed");
    assert.equal(button.hidden, true);
    audio.play(new Uint8Array(4), 1201);
    assert.equal(audio.context.sources.length, 1);
});

test("a frozen audio clock offers recovery, but a stopped or muted session stays silent", () => {
    const {audio, button, visibility, checkClock} = setup();
    visibility(true);
    visibility(false);
    assert.equal(audio.context, null);
    assert.equal(button.hidden, true);

    audio.open();
    audio.configure([48000, 1]);
    const frozen = audio.context;
    checkClock();
    assert.equal(button.hidden, false);
    button.dispatchEvent(new Event("click"));
    assert.equal(frozen.state, "closed");
    assert.equal(button.hidden, true);

    audio.close();
    checkClock();
    button.dispatchEvent(new Event("click"));
    assert.equal(audio.context, null);
    assert.equal(button.hidden, true);
});

test("clearing PCM during save reload leaves stalled audio recoverable", () => {
    const {audio, button, checkClock} = setup();
    audio.open();
    audio.configure([48000, 1]);
    const frozen = audio.context;
    const pcm = new Uint8Array(4);
    audio.play(pcm, 1001);
    assert.equal(frozen.sources.length, 1);

    audio.resetQueue();
    assert.equal(frozen.sources[0].stopped, true);
    checkClock();
    assert.equal(button.hidden, false);

    audio.resetQueue();
    audio.play(pcm, 1002);
    assert.equal(frozen.sources.length, 1);
    button.dispatchEvent(new Event("click"));
    audio.play(pcm, 1003);
    assert.equal(audio.context.sources.length, 1);
    assert.equal(button.hidden, true);
});
