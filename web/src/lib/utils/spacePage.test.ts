import { readFileSync } from 'node:fs';
import { describe, expect, it } from 'vitest';

describe('space page layout', () => {
	const source = readFileSync('src/routes/(app)/s/[spaceId]/+page.svelte', 'utf8');

	it('removes the Board section and exposes Manage space as a tab', () => {
		expect(source).not.toContain('SpacePanel');
		expect(source).not.toContain("id: 'board'");
		expect(source).not.toContain('mode-toolbar');
		expect(source).toContain("{ id: 'calendar', title: 'Calendar' }");
		expect(source).toContain("{ id: 'stats', title: 'Statistics' }");
		expect(source).toContain("{ id: 'manage', title: 'Manage space' }");
		expect(source).toContain("spaceView === 'manage'");
	});
});
