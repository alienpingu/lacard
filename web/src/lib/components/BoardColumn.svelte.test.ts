import { userEvent } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';

import type { Card, ColumnView } from '$lib/api/types';
import type { BoardStore } from '$lib/stores/board.svelte';

import BoardColumn from './BoardColumn.svelte';

function card(id: string, title: string, position: number): Card {
	return {
		id,
		board_id: 'board',
		title,
		description: '',
		position,
		descendant_estimate: 0,
		descendant_count: 0,
		comment_count: 0,
		done: false,
		blocked: false,
		created_by: 'user',
		created_at: '',
		updated_at: ''
	};
}

function column(cards: Card[]): ColumnView {
	return {
		id: 'column',
		board_id: 'board',
		title: 'Todo',
		position: 1024,
		cards,
		created_at: '',
		updated_at: ''
	};
}

function boardStore(): BoardStore {
	return {
		boardId: 'board',
		moving: false,
		dragging: false,
		member: () => undefined
	} as unknown as BoardStore;
}

describe('BoardColumn drag and drop', () => {
	it('persists a keyboard reorder only when drag mode ends', async () => {
		const onMoveCard = vi.fn(async () => {});
		const screen = await render(BoardColumn, {
			props: {
				column: column([
					card('a', 'Alpha', 1024),
					card('b', 'Beta', 2048),
					card('c', 'Gamma', 3072)
				]),
				onMoveCard
			},
			context: new Map([['board', boardStore()]])
		});

		const first = screen.container.querySelector('article.card') as HTMLElement;
		await expect.poll(() => first.tabIndex).toBe(0);

		first.focus();
		await userEvent.keyboard(' ');
		await userEvent.keyboard('{ArrowDown}');

		expect(onMoveCard).not.toHaveBeenCalled();

		await userEvent.keyboard(' ');

		await expect.poll(() => onMoveCard.mock.calls.length).toBe(1);
		expect(onMoveCard).toHaveBeenCalledWith('a', 'column', { before_id: 'c' });
	});

	it('keeps keyboard dragging available for cards added later', async () => {
		const screen = await render(BoardColumn, {
			props: {
				column: column([card('a', 'Alpha', 1024), card('b', 'Beta', 2048)]),
				onMoveCard: async () => {}
			},
			context: new Map([['board', boardStore()]])
		});

		await screen.rerender({
			column: column([card('a', 'Alpha', 1024), card('b', 'Beta', 2048), card('c', 'Gamma', 3072)])
		});

		await expect.poll(() => screen.container.querySelectorAll('article.card').length).toBe(3);

		const items = Array.from(screen.container.querySelectorAll<HTMLElement>('article.card'));
		for (const item of items) {
			await expect.poll(() => item.tabIndex).toBe(0);
			expect(item.getAttribute('role')).toBe('listitem');
		}
	});

	it('re-enables keyboard dragging when filters are cleared', async () => {
		const screen = await render(BoardColumn, {
			props: {
				column: column([card('a', 'Alpha', 1024), card('b', 'Beta', 2048)]),
				dragEnabled: false,
				onMoveCard: async () => {}
			},
			context: new Map([['board', boardStore()]])
		});

		await screen.rerender({ dragEnabled: true });

		const first = screen.container.querySelector('article.card') as HTMLElement;
		await expect.poll(() => first.tabIndex).toBe(0);
		expect(first.getAttribute('role')).toBe('listitem');
	});
});

describe('BoardColumn overflow containment', () => {
	it('keeps a long card list scrollable inside the column', async () => {
		const cards = Array.from({ length: 40 }, (_, index) =>
			card(
				`card-${index}`,
				`Very long card title ${index} ${'with-a-long-unbroken-token-'.repeat(6)}`,
				1024 * (index + 1)
			)
		);
		document.documentElement.style.setProperty('--lacard-topbar', '56px');
		const screen = await render(BoardColumn, {
			props: { column: column(cards), dragEnabled: false, onMoveCard: async () => {} },
			context: new Map([['board', boardStore()]])
		});

		const columnEl = screen.container.querySelector('section.column') as HTMLElement;
		const list = columnEl.querySelector('section.cards') as HTMLElement;
		await expect.poll(() => list.scrollHeight).toBeGreaterThan(list.clientHeight);
		expect(list.clientHeight).toBeLessThanOrEqual(columnEl.clientHeight);

		const listRect = list.getBoundingClientRect();
		const columnRect = columnEl.getBoundingClientRect();
		expect(listRect.right).toBeLessThanOrEqual(columnRect.right + 1);
		expect(listRect.bottom).toBeLessThanOrEqual(columnRect.bottom + 1);
		expect(columnRect.height).toBeLessThanOrEqual(window.innerHeight);

		list.scrollTop = list.scrollHeight;
		await expect.poll(() => list.scrollTop).toBeGreaterThan(0);
		const last = list.querySelector('article.card:last-child') as HTMLElement;
		const lastRect = last.getBoundingClientRect();
		expect(lastRect.bottom).toBeLessThanOrEqual(listRect.bottom + 1);
	});
});
