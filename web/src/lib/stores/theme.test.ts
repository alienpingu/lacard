import { describe, expect, it } from 'vitest';

import { normalizeTheme, theme } from './theme.svelte';

describe('theme storage migration', () => {
	it('maps legacy themes to light or dark only', () => {
		expect(normalizeTheme('light')).toBe('light');
		expect(normalizeTheme('bright')).toBe('light');
		expect(normalizeTheme('day')).toBe('light');
		expect(normalizeTheme('atom-one')).toBe('light');
		expect(normalizeTheme('dusk')).toBe('dark');
		expect(normalizeTheme('one-dark')).toBe('dark');
		expect(normalizeTheme('monokai-pro')).toBe('dark');
		expect(normalizeTheme(null)).toBe('dark');
	});
});

describe('theme options', () => {
	it('offers only light and dark', () => {
		expect(theme.options).toEqual(['light', 'dark']);
		expect(theme.label('light')).toBe('Light');
		expect(theme.label('dark')).toBe('Dark');
	});
});
