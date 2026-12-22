const snapshotDatabase = "gomeboycolor-snapshots";
const snapshotStore = "snapshots";
const snapshotLimit = 5;

function openSnapshotDatabase() {
    return new Promise((resolve, reject) => {
        const request = indexedDB.open(snapshotDatabase, 1);
        request.onupgradeneeded = () => request.result.createObjectStore(snapshotStore);
        request.onsuccess = () => resolve(request.result);
        request.onerror = () => reject(request.error);
        request.onblocked = () => {
            request.onsuccess = () => request.result.close();
            reject(new Error("The snapshot database is blocked by another tab."));
        };
    });
}

async function snapshotHistory(romHash, update) {
    const database = await openSnapshotDatabase();
    try {
        return await new Promise((resolve, reject) => {
            const transaction = database.transaction(snapshotStore, update ? "readwrite" : "readonly");
            const store = transaction.objectStore(snapshotStore);
            const request = store.get(romHash);
            let history;
            let updateError;
            request.onsuccess = () => {
                try {
                    history = decodeSnapshotHistory(request.result);
                    if (update) {
                        history = update(history);
                        if (history.length) {
                            store.put(history, romHash);
                        } else {
                            store.delete(romHash);
                        }
                    }
                } catch (error) {
                    updateError = error;
                    transaction.abort();
                }
            };
            transaction.oncomplete = () => resolve(history);
            transaction.onabort = () => reject(updateError || transaction.error || new Error("The snapshot transaction was aborted."));
        });
    } finally {
        database.close();
    }
}

function decodeSnapshotHistory(record) {
    if (record === undefined) {
        return [];
    }
    if (record instanceof Uint8Array && record.byteLength > 0) {
        return [{id: "legacy", savedAt: null, data: record}];
    }
    if (Array.isArray(record) && record.length <= snapshotLimit &&
        record.every(save => save && typeof save.id === "string" &&
            (save.savedAt === null || Number.isFinite(save.savedAt)) &&
            save.data instanceof Uint8Array && save.data.byteLength > 0)) {
        return record;
    }
    throw new Error("The stored save history is invalid.");
}

async function withSnapshotModes(saves) {
    return Promise.all(saves.map(async save => {
        if (typeof save.colorHardware === "boolean") return save;
        return {...save, colorHardware: await readSnapshotMode(save.data)};
    }));
}

async function readSnapshotMode(data) {
    try {
        const stream = new Blob([data]).stream().pipeThrough(new DecompressionStream("gzip"));
        // Match the core's decoded size limit for save states.
        let size = 0;
        const bounded = stream.pipeThrough(new TransformStream({
            transform(chunk, controller) {
                size += chunk.byteLength;
                if (size > 2 * 1024 * 1024) throw new Error("Save state exceeds the size limit.");
                controller.enqueue(chunk);
            }
        }));
        const {version, state} = await new Response(bounded).json();
        if (version === 1 && typeof state?.in_boot_mode === "boolean") {
            // The memory bus switches mode at the end of boot. The GPU mode
            // also depends on the cartridge, so use the memory bus after boot.
            const mode = state.in_boot_mode ? state.color_mode : state.mmu?.ColorHardware;
            if (typeof mode === "boolean") return mode;
        }
    } catch {
        // The picker can still show the save and let the emulator try to restore it.
    }
    return null;
}

function readSnapshots(romHash) {
    return snapshotHistory(romHash);
}

function writeSnapshot(romHash, snapshot, preview, colorHardware) {
    const id = crypto.getRandomValues(new Uint32Array(4)).join("-");
    return snapshotHistory(romHash, history => [
        {id, savedAt: Date.now(), data: snapshot, preview, colorHardware}, ...history
    ].slice(0, snapshotLimit));
}

async function deleteSnapshot(romHash, id) {
    // Safari can lose access to a Blob's backing file when the IndexedDB
    // record that supplied it is overwritten. Copy previews before rewriting it.
    const previews = new Map();
    const history = await readSnapshots(romHash);
    await Promise.all(history.filter(save => save.id !== id && save.preview instanceof Blob).map(async save => {
        try {
            const bytes = await save.preview.arrayBuffer();
            previews.set(save.id, new Blob([bytes], {type: save.preview.type}));
        } catch (error) {
            console.warn("Could not copy a save preview", error);
        }
    }));

    return snapshotHistory(romHash, current => current.filter(save => save.id !== id).map(save => {
        const preview = previews.get(save.id);
        return preview ? {...save, preview} : save;
    }));
}
