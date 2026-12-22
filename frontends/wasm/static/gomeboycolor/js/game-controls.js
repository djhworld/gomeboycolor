// Key codes used by the worker's control scheme.
const gameKeyCodes = new Map([
	["ArrowLeft", 37], ["ArrowUp", 38], ["ArrowRight", 39], ["ArrowDown", 40],
	["a", 65], ["s", 83], ["x", 88], ["z", 90]
]);

class GameControls {
	constructor(controls, sendKey) {
		this.controls = controls;
		this.sendKey = sendKey;
		this.dPad = controls.querySelector(".d-pad");
		this.actionButtons = controls.querySelector(".action-buttons");
		this.buttons = new Map(Array.from(controls.querySelectorAll("[data-game-key]"),
			button => [button.dataset.gameKey, button]));
		this.sources = new Map();
		this.pressed = new Set();

		// iOS can start text selection even when pointerdown is canceled.
		controls.addEventListener("touchstart", event => {
			if (event.target.closest(".d-pad, .action-buttons, [data-game-key]")) event.preventDefault();
		}, {passive: false});
		controls.addEventListener("pointerdown", event => this.pointerDown(event));
		controls.addEventListener("pointermove", event => {
			const source = `pointer:${event.pointerId}`;
			if (!this.sources.has(source)) return;
			if (this.dPad.hasPointerCapture(event.pointerId)) {
				this.setSource(source, this.directionsAt(event));
			} else if (this.actionButtons.hasPointerCapture(event.pointerId)) {
				this.setSource(source, this.actionsAt(event));
			}
		});
		for (const type of ["pointerup", "pointercancel", "lostpointercapture"]) {
			controls.addEventListener(type, event => this.setSource(`pointer:${event.pointerId}`, null));
		}
		controls.addEventListener("click", event => {
			const key = event.target.closest("[data-game-key]")?.dataset.gameKey;
			// Assistive activation can deliver a click without a pointer or key event.
			if (this.controls.disabled || event.detail !== 0 || !key) return;
			const source = Symbol(key);
			this.setSource(source, [key]);
			setTimeout(() => this.setSource(source, null), 100);
		});
		controls.addEventListener("contextmenu", event => event.preventDefault());

		document.addEventListener("keydown", event => this.keyDown(event));
		document.addEventListener("keyup", event => {
			const source = `keyboard:${event.code || event.key}`;
			if (this.sources.has(source)) {
				event.preventDefault();
				this.setSource(source, null);
			}
		});
		window.addEventListener("blur", () => this.releaseAll());
		document.addEventListener("visibilitychange", () => {
			if (document.hidden) this.releaseAll();
		});
	}

	setEnabled(enabled) {
		if (!enabled) this.releaseAll();
		this.controls.disabled = !enabled;
	}

	pointerDown(event) {
		if (this.controls.disabled || event.button !== 0) return;

		const selector = event.pointerType === "touch"
			? ".d-pad, .action-buttons"
			: ".d-pad";
		const target = event.target.closest(selector) || event.target.closest("[data-game-key]");
		if (!target) return;
		event.preventDefault();

		let keys;
		if (target === this.dPad) {
			keys = this.directionsAt(event);
		} else if (target === this.actionButtons) {
			keys = this.actionsAt(event);
		} else {
			keys = [target.dataset.gameKey];
		}
		target.setPointerCapture(event.pointerId);
		this.setSource(`pointer:${event.pointerId}`, keys);
	}

	actionsAt(event) {
		const {left, right, top, bottom} = this.actionButtons.getBoundingClientRect();
		const {clientX: x, clientY: y} = event;
		if (x < left || x >= right || y < top || y >= bottom) return [];

		const buttonB = this.buttons.get("x").getBoundingClientRect();
		const buttonA = this.buttons.get("z").getBoundingClientRect();
		const middle = (buttonB.right + buttonA.left) / 2;
		// The shared area extends into the inner edge of each button.
		const overlap = Math.min(buttonB.width, buttonA.width) / 4;
		if (x < middle - overlap) return ["x"];
		if (x > middle + overlap) return ["z"];
		return ["x", "z"];
	}

	directionsAt(event) {
		const {left, top, width, height} = this.dPad.getBoundingClientRect();
		const x = (event.clientX - left) / (width / 2) - 1;
		const y = (event.clientY - top) / (height / 2) - 1;
		const horizontal = Math.abs(x);
		const vertical = Math.abs(y);
		const touch = event.pointerType === "touch";
		// Once captured, a touch can drift slightly beyond the edge of the pad.
		const edge = touch ? 1.2 : 1;
		if (horizontal >= edge || vertical >= edge) return [];
		if (touch && Math.hypot(x, y) < 0.22) return [];

		// On touch, require a deliberate movement along both axes for a diagonal.
		const horizontalThreshold = touch ? vertical * 0.6 : 1 / 3;
		const verticalThreshold = touch ? horizontal * 0.6 : 1 / 3;
		const directions = [];
		if (horizontal > horizontalThreshold) directions.push(x < 0 ? "ArrowLeft" : "ArrowRight");
		if (vertical > verticalThreshold) directions.push(y < 0 ? "ArrowUp" : "ArrowDown");
		return directions;
	}

	keyDown(event) {
		if (this.controls.disabled || event.ctrlKey || event.metaKey || event.altKey ||
			event.target.closest("input, select, textarea, [contenteditable], .modal, dialog")) return;

		let key = event.key.length === 1 ? event.key.toLowerCase() : event.key;
		if (key === "Enter" || key === " ") key = event.target.dataset.gameKey;
		if (!gameKeyCodes.has(key)) return;

		event.preventDefault();
		if (!event.repeat) this.setSource(`keyboard:${event.code || event.key}`, [key]);
	}

	setSource(source, keys) {
		if (keys) {
			this.sources.set(source, keys);
		} else if (!this.sources.delete(source)) {
			return;
		}
		this.updatePressed();
	}

	releaseAll() {
		this.sources.clear();
		this.updatePressed();
	}

	updatePressed() {
		// Keep a key held until every finger or keyboard key holding it is released.
		const next = new Set();
		for (const keys of this.sources.values()) {
			for (const key of keys) next.add(key);
		}
		for (const key of this.pressed) {
			if (!next.has(key)) this.sendKey("ku", gameKeyCodes.get(key));
		}
		for (const key of next) {
			if (!this.pressed.has(key)) this.sendKey("kd", gameKeyCodes.get(key));
		}
		for (const [key, button] of this.buttons) {
			button.classList.toggle("is-pressed", next.has(key));
		}
		this.pressed = next;
	}
}
