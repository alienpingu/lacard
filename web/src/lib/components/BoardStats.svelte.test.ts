import { describe, expect, it } from 'vitest';
import { render } from 'vitest-browser-svelte';

import type { Card, ColumnView } from '$lib/api/types';
import type { BoardStore } from '$lib/stores/board.svelte';

import BoardStats from './BoardStats.svelte';

function card(id: string, columnId: string, done = false, estimate?: number): Card {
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
		updated_at: '',
		estimate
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

describe('BoardStats column points bar chart', () => {
	it('renders one bar per column with summed point values including zero columns', async () => {
		const columns = [
			column('todo', 'Todo', [card('t1', 'todo', false, 5), card('t2', 'todo', false, 2.5)]),
			column('doing', 'Doing', []),
			column('done', 'Done', [card('x1', 'done', true, 3)])
		];
		const screen = await render(BoardStats, {
			props: { columns },
			context: new Map([['board', boardStore()]])
		});
		const chart = screen.container.querySelector('.obc-bar-chart')!;
		expect(chart).not.toBeNull();
		const bars = Array.from(chart.querySelectorAll<HTMLElement>('.bar-column'));
		expect(bars).toHaveLength(3);
		expect(bars.map((bar) => bar.getAttribute('aria-label'))).toEqual([
			'Todo: 7.5 pt',
			'Doing: 0 pt',
			'Done: 3 pt'
		]);
		expect(bars[0].querySelector<HTMLElement>('.bar-fill')?.style.height).toBe('100%');
		expect(bars[1].querySelector<HTMLElement>('.bar-fill')?.style.height).toBe('0%');
		expect(bars[2].querySelector<HTMLElement>('.bar-fill')?.style.height).toBe('40%');
	});
});

describe('BoardStats dense chart handling', () => {
	it('aggregates series beyond the top 8 into Other for both charts', async () => {
		const columns = Array.from({ length: 10 }, (_, index) =>
			column(`c${index}`, `Column ${String(index + 1).padStart(2, '0')}`, [
				card(`card-${index}`, `c${index}`, false, index + 1)
			])
		);
		const screen = await render(BoardStats, {
			props: { columns },
			context: new Map([['board', boardStore()]])
		});
		const donut = screen.container.querySelector('obc-donut-chart') as HTMLElement & {
			data: { label: string; value: number }[];
			legend: boolean;
			showOuterLabels: boolean;
		};
		await expect.poll(() => donut.data.length).toBe(9);
		expect(donut.data.map((item) => item.label)).toContain('Other');
		expect(donut.data.reduce((sum, item) => sum + item.value, 0)).toBe(10);
		await expect.poll(() => donut.legend).toBe(false);
		expect(donut.showOuterLabels).toBe(false);
		expect(screen.container.querySelectorAll('.donut-legend li')).toHaveLength(9);
		expect(screen.container.querySelector('.donut-legend')?.textContent).toContain('Other');

		const bars = Array.from(screen.container.querySelectorAll<HTMLElement>('.bar-column'));
		expect(bars).toHaveLength(9);
		const otherBar = bars[bars.length - 1];
		expect(otherBar.querySelector('.bar-track .bar-label')?.textContent).toBe('Other');
		expect(otherBar.getAttribute('title')).toContain('Other');
		const topBar = bars[0];
		expect(topBar.getAttribute('title')).toContain('Column 10');
		expect(topBar.querySelector('.bar-track .bar-label')?.textContent).toBe('Column 10');
	});
});
