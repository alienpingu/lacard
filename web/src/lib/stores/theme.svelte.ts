export type Theme =
	| 'bright'
	| 'day'
	| 'dusk'
	| 'night'
	| 'one-dark'
	| 'material'
	| 'dracula'
	| 'catppuccin'
	| 'atom-one'
	| 'darcula-darker'
	| 'nightfall'
	| 'hiberbee'
	| 'gradianto'
	| 'xcode-dark'
	| 'trash-panda'
	| 'gerry'
	| 'monokai-pro';

type BaseTheme = 'bright' | 'day' | 'dusk' | 'night';

type ThemeDefinition = {
	id: Theme;
	label: string;
	base: BaseTheme;
	group: 'OpenBridge' | 'Classic';
};

const STORAGE_KEY = 'lacard-theme';

const THEMES: ThemeDefinition[] = [
	{ id: 'dusk', label: 'Dusk', base: 'dusk', group: 'OpenBridge' },
	{ id: 'night', label: 'Night', base: 'night', group: 'OpenBridge' },
	{ id: 'bright', label: 'Bright', base: 'bright', group: 'OpenBridge' },
	{ id: 'day', label: 'Day', base: 'day', group: 'OpenBridge' },
	{ id: 'one-dark', label: 'One Dark', base: 'dusk', group: 'Classic' },
	{ id: 'material', label: 'Material Theme UI', base: 'dusk', group: 'Classic' },
	{ id: 'dracula', label: 'Dracula', base: 'dusk', group: 'Classic' },
	{ id: 'catppuccin', label: 'Catppuccin', base: 'dusk', group: 'Classic' },
	{ id: 'atom-one', label: 'Atom One', base: 'day', group: 'Classic' },
	{ id: 'darcula-darker', label: 'Darcula Darker', base: 'dusk', group: 'Classic' },
	{ id: 'nightfall', label: 'Nightfall', base: 'dusk', group: 'Classic' },
	{ id: 'hiberbee', label: 'Hiberbee', base: 'dusk', group: 'Classic' },
	{ id: 'gradianto', label: 'Gradianto', base: 'dusk', group: 'Classic' },
	{ id: 'xcode-dark', label: 'Xcode-Dark', base: 'dusk', group: 'Classic' },
	{ id: 'trash-panda', label: 'Trash Panda', base: 'dusk', group: 'Classic' },
	{ id: 'gerry', label: 'Gerry Themes', base: 'dusk', group: 'Classic' },
	{ id: 'monokai-pro', label: 'Monokai Pro', base: 'dusk', group: 'Classic' }
];

const BY_ID = new Map(THEMES.map((definition) => [definition.id, definition]));
const FALLBACK = BY_ID.get('dusk')!;

let current = $state<Theme>('dusk');

function isTheme(value: string): value is Theme {
	return BY_ID.has(value as Theme);
}

function apply(value: Theme): void {
	const definition = BY_ID.get(value) ?? FALLBACK;
	current = definition.id;
	if (typeof document === 'undefined') return;
	const root = document.documentElement;
	root.dataset.obcTheme = definition.base;
	if (definition.group === 'Classic') {
		root.dataset.theme = definition.id;
	} else {
		delete root.dataset.theme;
	}
	try {
		localStorage.setItem(STORAGE_KEY, definition.id);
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
	apply(saved && isTheme(saved) ? saved : 'dusk');
}

export const theme = {
	get value() {
		return current;
	},
	get options() {
		return THEMES.map((definition) => definition.id);
	},
	get groups() {
		return (['OpenBridge', 'Classic'] as const).map((group) => ({
			label: group,
			options: THEMES.filter((definition) => definition.group === group).map(
				(definition) => definition.id
			)
		}));
	},
	label(value: Theme): string {
		return BY_ID.get(value)?.label ?? value;
	},
	set: apply,
	init
};
