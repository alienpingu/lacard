import { TRIGGERS, SOURCES } from 'svelte-dnd-action';
import { userEvent } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';

import type { Card } from '$lib/api/types';
import type { BoardStore } from '$lib/stores/board.svelte';

import CardChildren from './CardChildren.svelte';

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

describe('CardChildren drag', () => {
	it('reorders sub-cards from the board with the keyboard drag handle', async () => {
		const moveCard = vi.fn((...args: unknown[]) => {
			void args;
			return Promise.resolve(card('a', 'Alpha'));
		});
		const store = {
			boardId: 'board',
			dragging: false,
			moving: false,
			moveCard,
			updateCard: () => Promise.resolve({})
		} as unknown as BoardStore;
		const parent = card('parent', 'Parent', {
			children: [
				card('a', 'Alpha', { parent_id: 'parent' }),
				card('b', 'Beta', { parent_id: 'parent' })
			]
		});
		const screen = await render(CardChildren, {
			props: { card: parent },
			context: new Map([['board', store]])
		});
		const rows = Array.from(screen.container.querySelectorAll<HTMLElement>('li.subcard'));
		expect(rows).toHaveLength(2);
		await expect.poll(() => rows[0].tabIndex).toBe(0);
		rows[0].focus();
		await userEvent.keyboard(' ');
		await userEvent.keyboard('{ArrowDown}');
		expect(moveCard).not.toHaveBeenCalled();
		await userEvent.keyboard(' ');
		await expect.poll(() => moveCard.mock.calls.length).toBe(1);
		expect(moveCard).toHaveBeenCalledWith('a', { parent_id: 'parent', after_id: 'b' });
	});

	it('drops a sub-card from another parent into this children zone', async () => {
		const moveCard = vi.fn((...args: unknown[]) => {
			void args;
			return Promise.resolve(card('a', 'Alpha'));
		});
		const store = {
			boardId: 'board',
			dragging: false,
			moving: false,
			moveCard,
			updateCard: () => Promise.resolve({})
		} as unknown as BoardStore;
		const parent = card('parent', 'Parent', {
			children: [card('b', 'Beta', { parent_id: 'parent' })]
		});
		const screen = await render(CardChildren, {
			props: { card: parent },
			context: new Map([['board', store]])
		});
		const list = screen.container.querySelector<HTMLElement>('ul.subcards')!;
		const incoming = card('a', 'Alpha', { parent_id: 'other-parent' });
		const target = card('b', 'Beta', { parent_id: 'parent' });
		list.dispatchEvent(
			new CustomEvent('finalize', {
				detail: {
					items: [incoming, target],
					info: { trigger: TRIGGERS.DROPPED_INTO_ANOTHER, id: incoming.id, source: SOURCES.POINTER }
				}
			})
		);
		await expect.poll(() => moveCard.mock.calls.length).toBe(1);
		expect(moveCard).toHaveBeenCalledWith('a', { parent_id: 'parent', before_id: 'b' });
	});
});
