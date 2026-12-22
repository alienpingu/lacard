import { readFileSync } from 'node:fs';
import { describe, expect, it } from 'vitest';

import { AVATAR_PALETTE, chartPalette, DEFAULT_TAG_COLOR } from './palette';

describe('provided light/dark palette', () => {
	it('is declared in app.css with the exact light and dark tokens', () => {
		const css = readFileSync('src/app.css', 'utf8');
		for (const token of [
			'--bg-canvas: #f4f5f6',
			'--bg-sidebar: #eceef0',
			'--bg-surface: #ffffff',
			'--border-subtle: #e2e5e9',
			'--text-primary: #181a1f',
			'--accent: #ea580c',
			'--status-info: #2563eb',
			'--status-ok: #16a34a',
			'--status-danger: #dc2626',
			'--accent-contrast: #0f1115'
		]) {
			expect(css).toContain(token);
		}
		expect(css).toContain(":root[data-theme='dark']");
		for (const token of [
			'--bg-canvas: #0f1115',
			'--bg-sidebar: #14171d',
			'--bg-surface: #191d24',
			'--border-subtle: #282e3a',
			'--text-primary: #eceff4',
			'--accent: #f97316',
			'--status-info: #60a5fa',
			'--status-ok: #4ade80',
			'--status-danger: #f87171'
		]) {
			expect(css).toContain(token);
		}
	});

	it('uses palette-backed avatar/cursor/chart colors', () => {
		expect(AVATAR_PALETTE.every((color) => color.startsWith('var(--lacard-avatar-'))).toBe(true);
		expect(DEFAULT_TAG_COLOR).toBe('#ea580c');
		expect(chartPalette().length).toBeGreaterThanOrEqual(6);
	});
});
