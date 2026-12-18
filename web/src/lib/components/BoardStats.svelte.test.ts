import { describe, expect, it } from 'vitest';
import { render } from 'vitest-browser-svelte';

import type { Card, ColumnView } from '$lib/api/types';
import type { BoardStore } from '$lib/stores/board.svelte';

import BoardStats from './BoardStats.svelte';

function card(id: string, columnId: string, done = false): Card {
	return {
		id,
		board_id: 'board',
		column_id: columnId,
		title: id,
		description: '',
		position: 1024,
		descendant_estimate: 0,
		descendant_count: 0,
		comment_count: 0,
		done,
		blocked: false,
		created_by: 'user',
		created_at: '',
		updated_at: ''
	};
}

function column(id: string, title: string, cards: Card[]): ColumnView {
	return {
		id,
		board_id: 'board',
		title,
		position: 1024,
		cards,
		created_at: '',
		updated_at: ''
	};
}

function boardStore(): BoardStore {
	return { members: [] } as unknown as BoardStore;
}

describe('BoardStats donut chart', () => {
	it('uses one slice per column and total is all cards across columns', async () => {
		const columns = [
			column('todo', 'Todo', [card('t1', 'todo'), card('t2', 'todo')]),
			column('doing', 'Doing', [card('d1', 'doing')]),
			column('done', 'Done', [card('x1', 'done', true), card('x2', 'done', true)])
		];
		const screen = await render(BoardStats, {
			props: { columns },
			context: new Map([['board', boardStore()]])
		});
		const donut = screen.container.querySelector('obc-donut-chart') as HTMLElement & {
			data: { label: string; value: number }[];
			colors: string[];
		};
		expect(donut).not.toBeNull();
		await expect.poll(() => donut.data.length).toBe(3);
		const values = Object.fromEntries(donut.data.map((item) => [item.label, item.value]));
		expect(values).toEqual({ Doing: 1, Done: 2, Todo: 2 });
		expect(donut.data.reduce((sum, item) => sum + item.value, 0)).toBe(5);
		expect(donut.colors).toHaveLength(3);
		expect(new Set(donut.colors).size).toBe(3);
	});

	it('renders a clean empty state when there are no cards', async () => {
		const screen = await render(BoardStats, {
			props: { columns: [column('todo', 'Todo', [])] },
			context: new Map([['board', boardStore()]])
		});
		expect(screen.container.querySelector('obc-donut-chart')).toBeNull();
		expect(screen.container.textContent).toContain('No cards in any column.');
	});
});
