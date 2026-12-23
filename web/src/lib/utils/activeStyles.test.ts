import { readFileSync } from 'node:fs';
import { describe, expect, it } from 'vitest';

describe('active toggle contrast', () => {
	it('uses accent tokens for pressed view toggles instead of hover gray', () => {
		const source = readFileSync('src/lib/components/BoardView.svelte', 'utf8');
		expect(source).toMatch(/\.subcards-toggle\[aria-pressed='true'\][^{]*\{[^}]*--lacard-accent/);
		expect(source).toMatch(
			/\.subcards-toggle\[aria-pressed='true'\][^{]*\{[^}]*--lacard-accent-soft/
		);
		expect(source).toMatch(/\.chip\.active\s*\{[^}]*--lacard-accent-soft/);
	});
});
