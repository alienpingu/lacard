export const AVATAR_PALETTE = [
	'var(--lacard-avatar-1)',
	'var(--lacard-avatar-2)',
	'var(--lacard-avatar-3)',
	'var(--lacard-avatar-4)',
	'var(--lacard-avatar-5)',
	'var(--lacard-avatar-6)',
	'var(--lacard-avatar-7)'
];

const LIGHT_CHART_PALETTE = ['#ea580c', '#c2410c', '#2563eb', '#16a34a', '#d97706', '#dc2626'];
const DARK_CHART_PALETTE = ['#f97316', '#fb923c', '#60a5fa', '#4ade80', '#fbbf24', '#f87171'];

export function chartPalette(): string[] {
	const dark = typeof document !== 'undefined' && document.documentElement.dataset.theme === 'dark';
	return dark ? DARK_CHART_PALETTE : LIGHT_CHART_PALETTE;
}

export const CURSOR_PALETTE = [
	'var(--lacard-avatar-1)',
	'var(--lacard-avatar-2)',
	'var(--lacard-avatar-3)',
	'var(--lacard-avatar-4)',
	'var(--lacard-avatar-5)',
	'var(--lacard-avatar-6)'
];

export const DEFAULT_TAG_COLOR = '#ea580c';
