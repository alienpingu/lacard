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

function boardStore(name = 'Board'): BoardStore {
	return {
		members: [],
		board: { id: 'board', name, role: 'owner', version: 1, created_at: '', updated_at: '' }
	} as unknown as BoardStore;
}

describe('BoardStats board-level points charts', () => {
	it('shows points per board and completed/remaining double bars', async () => {
		const columns = [
			column('alpha-todo', 'Alpha · Todo', [
				card('a1', 'alpha-todo', true, 5),
				card('a2', 'alpha-todo', false, 2)
			]),
			column('beta-todo', 'Beta · Todo', [card('b1', 'beta-todo', false, 3)])
		];
		const screen = await render(BoardStats, {
			props: { columns },
			context: new Map([['board', boardStore()]])
		});
		const bars = Array.from(
			screen.container.querySelectorAll<HTMLElement>('.obc-bar-chart .bar-column')
		);
		expect(bars.map((bar) => bar.getAttribute('aria-label'))).toEqual([
			'Alpha: 7 pt',
			'Beta: 3 pt'
		]);
		expect(screen.container.textContent).not.toContain('Points by column');

		const dual = Array.from(screen.container.querySelectorAll<HTMLElement>('.dual-column'));
		expect(dual.map((bar) => bar.getAttribute('aria-label'))).toEqual([
			'Alpha: 5 pt completed, 2 pt remaining',
			'Beta: 0 pt completed, 3 pt remaining'
		]);

		const donut = screen.container.querySelector('obc-donut-chart') as HTMLElement & {
			data: { label: string; value: number }[];
			centerReadoutLabel: string;
		};
		await expect.poll(() => donut.data.length).toBe(2);
		expect(donut.data).toEqual([
			{ label: 'Alpha', value: 7 },
			{ label: 'Beta', value: 3 }
		]);
		expect(donut.centerReadoutLabel).toBe('Points');
	});

	it('uses the board name for a single board view without prefixed columns', async () => {
		const columns = [column('todo', 'Todo', [card('t1', 'todo', false, 4)])];
		const screen = await render(BoardStats, {
			props: { columns, boardName: 'Roadmap' },
			context: new Map([['board', boardStore()]])
		});
		const bars = Array.from(
			screen.container.querySelectorAll<HTMLElement>('.obc-bar-chart .bar-column')
		);
		expect(bars.map((bar) => bar.getAttribute('aria-label'))).toEqual(['Roadmap: 4 pt']);
	});

	it('aggregates boards beyond the top 8 into Other for dense charts', async () => {
		const columns = Array.from({ length: 10 }, (_, index) =>
			column(`col-${index}`, `B${String(index + 1).padStart(2, '0')} · Todo`, [
				card(`card-${index}`, `col-${index}`, false, index + 1)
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
		expect(donut.data[donut.data.length - 1]).toEqual({ label: 'Other', value: 3 });
		expect(donut.data.reduce((sum, item) => sum + item.value, 0)).toBe(55);
		await expect.poll(() => donut.legend).toBe(false);
		expect(screen.container.querySelectorAll('.obc-bar-chart .bar-column')).toHaveLength(9);
		expect(screen.container.querySelectorAll('.dual-column')).toHaveLength(9);
		expect(screen.container.querySelectorAll('.donut-legend li')).toHaveLength(9);
	});

	it('renders a clean empty state when there are no points', async () => {
		const screen = await render(BoardStats, {
			props: { columns: [column('todo', 'Todo', [])] },
			context: new Map([['board', boardStore()]])
		});
		expect(screen.container.querySelector('obc-donut-chart')).toBeNull();
		expect(screen.container.textContent).toContain('No estimated points yet.');
	});
});
