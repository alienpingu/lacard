import { describe, expect, it } from 'vitest';
import { render } from 'vitest-browser-svelte';

import type { Card } from '$lib/api/types';
import type { BoardStore } from '$lib/stores/board.svelte';

import CardTile from './CardTile.svelte';

function card(id: string, title: string, overrides: Partial<Card> = {}): Card {
	return {
		id,
		board_id: 'board',
		title,
		description: '',
		position: 1024,
		descendant_estimate: 0,
		descendant_count: 0,
		comment_count: 0,
		done: false,
		blocked: false,
		created_by: 'user',
		created_at: '',
		updated_at: '',
		...overrides
	};
}

describe('CardTile sub-card collapse preference', () => {
	it('starts collapsed when the board preference is collapsed and still toggles manually', async () => {
		const child = card('child', 'Child card', { parent_id: 'parent' });
		const parent = card('parent', 'Parent card', {
			children: [child],
			descendant_count: 1
		});
		const store = {
			boardId: 'board',
			subcardsCollapsed: true,
			member: () => undefined,
			findCard: () => null,
			updateCard: async () => {}
		} as unknown as BoardStore;

		const screen = await render(CardTile, {
			props: { card: parent },
			context: new Map([['board', store]])
		});

		const toggle = screen.container.querySelector<HTMLButtonElement>('.children-toggle')!;
		expect(toggle.getAttribute('aria-expanded')).toBe('false');
		expect(screen.container.textContent).not.toContain('Child card');

		toggle.click();
		await expect.poll(() => toggle.getAttribute('aria-expanded')).toBe('true');
		expect(screen.container.textContent).toContain('Child card');
	});
});
