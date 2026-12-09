const KEY = 'lacard-cursor-settings';

type CursorSettings = {
	/** Broadcast my cursor to other board members. */
	send: boolean;
	/** Render other members' cursors. */
	receive: boolean;
};

function load(): CursorSettings {
	const fallback: CursorSettings = { send: true, receive: true };
	try {
		const raw = localStorage.getItem(KEY);
		if (!raw) return fallback;
		const parsed = JSON.parse(raw) as Partial<CursorSettings>;
		values = {
			send: parsed.send !== false,
			receive: parsed.receive !== false
		};
		return values;
	} catch {
		return fallback;
	}
}

let values = $state<CursorSettings>({ send: true, receive: true });

function persist(): void {
	try {
		localStorage.setItem(KEY, JSON.stringify(values));
	} catch {
		// Storage can be unavailable in private mode.
	}
}

export const cursorSettings = {
	get send(): boolean {
		return values.send;
	},
	get receive(): boolean {
		return values.receive;
	},
	load,
	setSend(value: boolean): void {
		values = { ...values, send: value };
		persist();
	},
	setReceive(value: boolean): void {
		values = { ...values, receive: value };
		persist();
	}
};
