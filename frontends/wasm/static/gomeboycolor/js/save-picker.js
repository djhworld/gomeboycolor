class SavePicker {
    constructor(dialog, {isColorModeEnabled, onPlay, onDelete, onCancel}) {
        this.dialog = dialog;
        this.options = dialog.querySelector("#save-options");
        this.confirmation = dialog.querySelector("#delete-save-confirmation");
        this.colorWarning = dialog.querySelector("#color-mode-warning");
        this.cancelColorOverride = this.colorWarning.querySelector("#cancel-color-override");
        this.saves = null;
        this.deleteTarget = null;
        this.colorOverrideSave = null;
        this.previewURLs = [];
        this.onPlay = onPlay;
        this.onDelete = onDelete;
        this.onCancel = onCancel;
        this.controls = dialog.querySelector("fieldset");
        this.list = dialog.querySelector("#save-list");
        this.status = dialog.querySelector("#save-picker-status");
        this.resume = dialog.querySelector("#resume-save");
        this.fresh = dialog.querySelector("#start-fresh");
        this.dateFormat = new Intl.DateTimeFormat(undefined, {dateStyle: "medium", timeStyle: "medium"});
        this.relativeDateFormat = new Intl.RelativeTimeFormat(undefined, {numeric: "auto"});

        dialog.querySelector("form").addEventListener("submit", event => {
            event.preventDefault();
            const save = this.saves.find(item => item.id === this.selectedID());
            if (save?.colorHardware === true && !isColorModeEnabled()) {
                this.warnAboutColorMode(save);
            } else if (save) {
                this.play(save);
            }
        });
        this.fresh.addEventListener("click", () => this.play(null));
        this.cancelColorOverride.addEventListener("click", () => this.cancelColorWarning());
        this.colorWarning.querySelector("#continue-color-override").addEventListener("click", () => {
            const save = this.colorOverrideSave;
            this.showOptions();
            this.play(save);
        });
        dialog.querySelector("#cancel-save-picker").addEventListener("click", onCancel);
        dialog.addEventListener("keydown", event => {
            if (event.key === "Escape") {
                event.preventDefault();
                this.cancel();
            }
        });
        dialog.addEventListener("cancel", event => {
            if (event.cancelable) {
                event.preventDefault();
                this.cancel();
            }
        });
        dialog.addEventListener("close", () => {
            if (!dialog.open && this.saves) onCancel();
        });
        this.confirmation.querySelector("#keep-save").addEventListener("click", () => this.cancelDeletion());
        this.confirmation.querySelector("#delete-save").addEventListener("click", () => this.confirmDeletion());
    }

    show(name, saves, notice = "") {
        this.dialog.querySelector("#save-picker-title").textContent = notice ? "Save history unavailable" : "Resume game";
        this.dialog.querySelector("#save-rom-name").textContent = name;
        this.dialog.querySelector(".save-hint").hidden = Boolean(notice);
        this.setBusy(false, notice);
        this.render(saves);
        this.dialog.showModal();
        this.timeUpdate = setInterval(() => this.updateSaveTimes(), 1000);
        (saves.length ? this.resume : this.fresh).focus();
    }

    hide() {
        clearInterval(this.timeUpdate);
        this.saves = null;
        this.dialog.close();
        this.showOptions();
        this.clearList();
    }

    selectedID() {
        return this.list.querySelector("input:checked")?.value;
    }

    clearList() {
        this.list.replaceChildren();
        for (const url of this.previewURLs) {
            URL.revokeObjectURL(url);
        }
        this.previewURLs = [];
    }

    render(saves, selectedID = saves[0]?.id) {
        this.saves = saves;
        const selection = saves.some(save => save.id === selectedID) ? selectedID : saves[0]?.id;
        const showPreviews = saves.some(save => save.preview instanceof Blob);
        this.clearList();
        for (const [index, save] of saves.entries()) {
            const label = save.savedAt === null ? "Date unavailable" : this.dateFormat.format(save.savedAt);
            const row = document.createElement("li");
            const choice = document.createElement("label");
            const radio = document.createElement("input");
            radio.type = "radio";
            radio.name = "save";
            radio.value = save.id;
            radio.checked = save.id === selection;

            const details = document.createElement("span");
            details.className = "save-details";
            if (index === 0) {
                const latest = document.createElement("strong");
                latest.textContent = "Latest save";
                details.append(latest);
            }
            const date = document.createElement(save.savedAt === null ? "span" : "time");
            if (save.savedAt === null) {
                date.textContent = label;
            } else {
                date.dateTime = new Date(save.savedAt).toISOString();
                const age = document.createElement("span");
                age.className = "save-age";
                const timestamp = document.createElement("small");
                timestamp.className = "save-timestamp";
                timestamp.textContent = label;
                date.append(age, timestamp);
            }
            const mode = document.createElement("span");
            mode.className = "save-mode";
            if (save.colorHardware === true) {
                mode.classList.add("save-mode-color");
                mode.textContent = "Color";
            } else {
                mode.textContent = save.colorHardware === false ? "Non-color" : "Mode unavailable";
            }
            details.append(date, mode);
            choice.append(radio);
            if (showPreviews) {
                if (save.preview instanceof Blob) {
                    const image = document.createElement("img");
                    const url = URL.createObjectURL(save.preview);
                    this.previewURLs.push(url);
                    image.src = url;
                    image.alt = "";
                    image.className = "save-preview";
                    choice.append(image);
                } else {
                    const placeholder = document.createElement("span");
                    placeholder.className = "save-preview";
                    placeholder.textContent = "No preview";
                    placeholder.setAttribute("aria-hidden", "true");
                    choice.append(placeholder);
                }
            }
            choice.append(details);

            const remove = document.createElement("button");
            remove.type = "button";
            remove.className = "btn btn-outline-light btn-sm";
            remove.textContent = "Delete";
            remove.setAttribute("aria-label", save.savedAt === null ? "Delete undated save" : "Delete save from " + label);
            remove.addEventListener("click", () => this.askToDelete(save.id, label, remove));
            row.append(choice, remove);
            this.list.append(row);
        }
        this.resume.hidden = saves.length === 0;
        this.fresh.classList.toggle("btn-primary", saves.length === 0);
        this.fresh.classList.toggle("btn-outline-light", saves.length > 0);
        this.updateSaveTimes();
    }

    updateSaveTimes() {
        const now = Date.now();
        for (const date of this.list.querySelectorAll("time")) {
            const label = this.formatSaveAge(Date.parse(date.dateTime), now);
            const age = date.querySelector(".save-age");
            if (age.textContent !== label) age.textContent = label;
        }
    }

    formatSaveAge(savedAt, now) {
        const seconds = (savedAt - now) / 1000;
        if (Math.abs(seconds) < 60) {
            return this.relativeDateFormat.format(Math.trunc(seconds), "second");
        }
        if (Math.abs(seconds) < 3600) {
            return this.relativeDateFormat.format(Math.trunc(seconds / 60), "minute");
        }

        const saveDay = new Date(savedAt).setHours(0, 0, 0, 0);
        const currentDay = new Date(now).setHours(0, 0, 0, 0);
        // Local midnights can be 23 or 25 hours apart around a clock change.
        const days = Math.round((saveDay - currentDay) / 86_400_000);
        return days
            ? this.relativeDateFormat.format(days, "day")
            : this.relativeDateFormat.format(Math.trunc(seconds / 3600), "hour");
    }

    setBusy(busy, message) {
        this.controls.disabled = busy;
        this.status.textContent = message;
    }

    play(save) {
        this.setBusy(true, save ? "Loading save…" : "Starting game…");
        this.onPlay(save?.data ?? null);
    }

    restoreFailed(message) {
        this.setBusy(false, "Could not load this save. Choose another save or start a new game. " + message);
        this.list.querySelector("input:checked")?.focus();
    }

    askToDelete(id, label, button) {
        this.deleteTarget = {id, button};
        this.confirmation.querySelector("#delete-save-date").textContent = label;
        this.dialog.setAttribute("aria-labelledby", "delete-save-title");
        this.dialog.setAttribute("aria-describedby", "delete-save-date");
        this.options.hidden = true;
        this.confirmation.hidden = false;
        this.confirmation.querySelector("#keep-save").focus();
    }

    warnAboutColorMode(save) {
        this.colorOverrideSave = save;
        this.dialog.setAttribute("aria-labelledby", "color-mode-warning-title");
        this.dialog.setAttribute("aria-describedby", "color-mode-warning-description");
        this.options.hidden = true;
        this.colorWarning.hidden = false;
        this.cancelColorOverride.focus();
    }

    cancelColorWarning() {
        this.showOptions();
        this.resume.focus();
    }

    showOptions() {
        this.deleteTarget = null;
        this.colorOverrideSave = null;
        this.dialog.setAttribute("aria-labelledby", "save-picker-title");
        this.dialog.setAttribute("aria-describedby", "save-rom-name");
        this.confirmation.hidden = true;
        this.colorWarning.hidden = true;
        this.options.hidden = false;
    }

    cancelDeletion() {
        const {button} = this.deleteTarget;
        this.showOptions();
        button.focus();
    }

    cancel() {
        if (this.colorOverrideSave) {
            this.cancelColorWarning();
        } else if (this.deleteTarget) {
            this.cancelDeletion();
        } else if (!this.controls.disabled) {
            this.onCancel();
        }
    }

    async confirmDeletion() {
        const {id} = this.deleteTarget;
        this.showOptions();
        const selection = this.selectedID();
        this.setBusy(true, "Deleting save…");
        try {
            const saves = await this.onDelete(id);
            if (!this.dialog.open || !saves) return;
            this.render(saves, selection);
            this.setBusy(false, saves.length ? "Save deleted." : "No saves left for this ROM.");
            (this.list.querySelector("input:checked") || this.fresh).focus();
        } catch (error) {
            if (!this.dialog.open) return;
            this.setBusy(false, "Could not delete the save. " + error.message);
            this.list.querySelector("input:checked")?.focus();
        }
    }
}
