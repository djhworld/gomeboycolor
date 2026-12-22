class GameAudio {
    context = null;
    format = null;
    nextTime = 0;
    sources = new Set();
    discardBefore = 0;
    stalledAt = null;
    clockCheck = null;

    constructor(resumeButton) {
        this.resumeButton = resumeButton;
        resumeButton.addEventListener("click", () => {
            if (resumeButton.hidden) return;
            // WebKit can leave resume() pending on an interrupted context.
            // Create a fresh context within the tap and keep the worker's format.
            this.closeContext();
            this.open();
            this.updateResumeButton();
        });

        document.addEventListener("visibilitychange", () => {
            this.resetPlayback();
            this.updateResumeButton();
            this.resume();
        });
    }

    open() {
        const AudioContext = window.AudioContext || window.webkitAudioContext;
        if (!AudioContext) {
            return;
        }
        try {
            if (!this.context) {
                const context = new AudioContext();
                this.context = context;
                context.addEventListener("statechange", () => {
                    if (context !== this.context) return;
                    this.resetPlayback();
                    this.updateResumeButton();
                    this.checkClock();
                });
            }
            this.resume();
        } catch (error) {
            console.warn("Could not open audio", error);
        }
    }

    resume() {
        const context = this.context;
        if (!context || document.hidden || context.state === "closed") return;
        if (context.state !== "running") {
            context.resume().catch(error => console.warn("Could not resume audio", error));
        }
        this.checkClock();
    }

    checkClock() {
        const context = this.context;
        if (!this.format || document.hidden || context?.state !== "running") return;

        // WebKit can report "running" after returning to the page even when
        // the audio clock has stopped. Offer a fresh context in that case too.
        clearTimeout(this.clockCheck);
        const before = context.currentTime;
        this.clockCheck = setTimeout(() => {
            if (context.state === "running" && context.currentTime === before) {
                this.resetQueue();
                this.stalledAt = before;
                this.updateResumeButton();
            }
        }, 300);
    }

    configure([sampleRate, playbackRate]) {
        this.format = { sampleRate, playbackRate };
        this.updateResumeButton();
        this.resume();
    }

    updateResumeButton() {
        const playing = this.context?.state === "running" && this.stalledAt === null;
        this.resumeButton.hidden = !this.format || document.hidden || playing;
    }

    resetPlayback() {
        clearTimeout(this.clockCheck);
        this.stalledAt = null;
        this.resetQueue();
    }

    resetQueue() {
        for (const source of this.sources) {
            source.disconnect();
            source.stop();
        }
        this.sources.clear();
        this.nextTime = 0;
        this.discardBefore = performance.timeOrigin + performance.now();
    }

    play(bytes, capturedAt) {
        const context = this.context;
        if (document.hidden || context?.state !== "running" || !this.format || capturedAt < this.discardBefore) {
            return;
        }

        const now = context.currentTime;
        if (this.stalledAt !== null) {
            if (now === this.stalledAt) return;
            this.stalledAt = null;
            this.updateResumeButton();
        }
        // Bound latency if the worker sends a burst of samples.
        if (this.nextTime - now > 0.12) {
            return;
        }
        if (this.nextTime <= now) {
            // Leave room for worker and main-thread scheduling jitter.
            this.nextTime = now + 0.04;
        }

        const { sampleRate, playbackRate } = this.format;
        const buffer = context.createBuffer(2, bytes.byteLength / 4, sampleRate);
        const pcm = new DataView(bytes.buffer, bytes.byteOffset, bytes.byteLength);
        const left = buffer.getChannelData(0);
        const right = buffer.getChannelData(1);
        for (let frame = 0; frame < buffer.length; frame++) {
            left[frame] = pcm.getInt16(frame * 4, true) / 32768;
            right[frame] = pcm.getInt16(frame * 4 + 2, true) / 32768;
        }

        const source = context.createBufferSource();
        source.buffer = buffer;
        source.playbackRate.value = playbackRate;
        source.connect(context.destination);
        source.addEventListener("ended", () => this.sources.delete(source));
        source.start(this.nextTime);
        this.sources.add(source);
        this.nextTime += buffer.duration / playbackRate;
    }

    playSaveConfirmation() {
        const context = this.context;
        if (document.hidden || context?.state !== "running" || this.stalledAt !== null) return;

        try {
            const start = context.currentTime;
            const end = start + 0.12;
            const tone = context.createOscillator();
            const volume = context.createGain();
            tone.type = "sine";
            tone.frequency.setValueAtTime(660, start);
            tone.frequency.exponentialRampToValueAtTime(880, start + 0.05);
            volume.gain.setValueAtTime(0, start);
            volume.gain.linearRampToValueAtTime(0.075, start + 0.01);
            volume.gain.exponentialRampToValueAtTime(0.001, end);
            tone.connect(volume);
            volume.connect(context.destination);
            tone.start(start);
            tone.stop(end);
        } catch (error) {
            console.warn("Could not play save confirmation", error);
        }
    }

    close() {
        this.format = null;
        this.closeContext();
        this.updateResumeButton();
    }

    closeContext() {
        this.resetPlayback();
        const context = this.context;
        this.context = null;
        if (context && context.state !== "closed") {
            context.close().catch(error => console.warn("Could not close audio", error));
        }
    }
}
