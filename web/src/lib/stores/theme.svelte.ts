export type Theme = 'bright' | 'day' | 'dusk' | 'night';

const STORAGE_KEY = 'lacard-theme';
const THEMES: Theme[] = ['bright', 'day', 'dusk', 'night'];

let current = $state<Theme>('dusk');

function apply(value: Theme): void {
	current = value;
	if (typeof document === 'undefined') return;
	document.documentElement.dataset.obcTheme = value;
	try {
		localStorage.setItem(STORAGE_KEY, value);
	} catch {
		// Storage can be unavailable in private mode.
	}
}

function init(): void {
	if (typeof window === 'undefined') return;
	let saved: string | null;
	try {
		saved = localStorage.getItem(STORAGE_KEY);
	} catch {
		saved = null;
	}
	apply(saved && THEMES.includes(saved as Theme) ? (saved as Theme) : 'dusk');
}

export const theme = {
	get value() {
		return current;
	},
	get options() {
		return THEMES;
	},
	set: apply,
	init
};
