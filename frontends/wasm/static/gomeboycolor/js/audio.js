class GameAudio {
    context = null;
    format = null;
    nextTime = 0;

    open() {
        const AudioContext = window.AudioContext || window.webkitAudioContext;
        if (!AudioContext) {
            return;
        }
        try {
            this.context ??= new AudioContext();
            this.context.resume().catch(error => console.warn("Could not resume audio", error));
        } catch (error) {
            console.warn("Could not open audio", error);
        }
    }

    configure([sampleRate, playbackRate]) {
        this.format = { sampleRate, playbackRate };
    }

    play(bytes) {
        const context = this.context;
        if (context?.state !== "running" || !this.format) {
            return;
        }

        const now = context.currentTime;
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
        source.start(this.nextTime);
        this.nextTime += buffer.duration / playbackRate;
    }

    close() {
        const context = this.context;
        this.context = null;
        this.format = null;
        this.nextTime = 0;
        if (context && context.state !== "closed") {
            context.close().catch(error => console.warn("Could not close audio", error));
        }
    }
}
