export type Theme = 'light' | 'dark';

const STORAGE_KEY = 'lacard-theme';
const OPTIONS: Theme[] = ['light', 'dark'];
const DARK_ALIASES = new Set([
	'dark',
	'dusk',
	'night',
	'one-dark',
	'material',
	'dracula',
	'catppuccin',
	'darcula-darker',
	'nightfall',
	'hiberbee',
	'gradianto',
	'xcode-dark',
	'trash-panda',
	'gerry',
	'monokai-pro'
]);

let current = $state<Theme>('dark');

export function normalizeTheme(value: string | null | undefined): Theme {
	if (!value) return 'dark';
	const normalized = value.trim().toLowerCase();
	if (
		normalized === 'light' ||
		normalized === 'bright' ||
		normalized === 'day' ||
		normalized === 'atom-one'
	) {
		return 'light';
	}
	return DARK_ALIASES.has(normalized) ? 'dark' : 'dark';
}

function apply(value: Theme): void {
	current = value;
	if (typeof document === 'undefined') return;
	const root = document.documentElement;
	// OpenBridge receives a matching base palette; app.css maps semantic tokens
	// to the provided LaCard light/dark palette.
	root.dataset.obcTheme = value === 'dark' ? 'dusk' : 'bright';
	if (value === 'dark') {
		root.dataset.theme = 'dark';
	} else {
		delete root.dataset.theme;
	}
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
	apply(normalizeTheme(saved));
}

export const theme = {
	get value() {
		return current;
	},
	get options() {
		return OPTIONS;
	},
	label(value: Theme): string {
		return value === 'dark' ? 'Dark' : 'Light';
	},
	set: apply,
	init
};
