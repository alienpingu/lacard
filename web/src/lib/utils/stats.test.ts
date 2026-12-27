import { describe, expect, it } from 'vitest';

import type { Card, ColumnView, Member } from '../api/types';

import {
	boardPointStats,
	boardStats,
	columnPointStats,
	columnPointTotals,
	limitChartSeries
} from './stats';

const now = new Date('2026-12-07T12:00:00Z');

function card(overrides: Partial<Card> = {}): Card {
	return {
		id: 'card-1',
		board_id: 'board-1',
		title: 'Card',
		description: '',
		position: 1024,
		descendant_estimate: 0,
		descendant_count: 0,
		comment_count: 0,
		done: false,
		blocked: false,
		created_by: 'user-1',
		created_at: '2026-12-01T00:00:00.000Z',
		updated_at: '2026-12-01T00:00:00.000Z',
		...overrides
	};
}

const member: Member = {
	user_id: 'user-1',
	email: 'a@example.com',
	display_name: 'Alice',
	role: 'owner',
	joined_at: '2026-12-01T00:00:00.000Z'
};

function columns(cards: Card[]): ColumnView[] {
	return [
		{
			id: 'column-1',
			board_id: 'board-1',
			title: 'Todo',
			position: 1024,
			created_at: '2026-12-01T00:00:00.000Z',
			updated_at: '2026-12-01T00:00:00.000Z',
			cards
		}
	];
}

describe('boardStats', () => {
	it('counts cards, completion, due buckets, estimates and comments', () => {
		const cards = [
			card({
				id: 'open',
				estimate: 5,
				assignee_id: 'user-1',
				due_at: '2026-12-06T12:00:00.000Z',
				comment_count: 2
			}),
			card({
				id: 'done',
				done: true,
				estimate: 3,
				due_at: '2026-12-07T12:00:00.000Z',
				comment_count: 1
			}),
			card({ id: 'child', parent_id: 'open', estimate: 2, blocked: true })
		];

		const stats = boardStats(columns(cards), [member], now);

		expect(stats.total).toBe(3);
		expect(stats.done).toBe(1);
		expect(stats.open).toBe(2);
		expect(stats.completion).toBeCloseTo(33.333, 2);
		expect(stats.overdue).toBe(1);
		expect(stats.blocked).toBe(1);
		expect(stats.unassigned).toBe(2);
		expect(stats.comments).toBe(3);
		expect(stats.estimateTotal).toBe(10);
		expect(stats.estimateDone).toBe(3);
		expect(stats.estimateRemaining).toBe(7);
		expect(stats.byColumn[0]?.label).toBe('Todo');
		expect(stats.byColumn[0]?.total).toBe(3);
		expect(stats.byAssignee.find((bucket) => bucket.key === 'user-1')?.label).toBe('Alice');
	});
});

describe('columnPointTotals', () => {
	it('returns one point total per column in order, including empty and sub-card rows', () => {
		const result = columnPointTotals([
			{
				id: 'todo',
				board_id: 'board-1',
				title: 'Todo',
				position: 1024,
				created_at: '',
				updated_at: '',
				cards: [
					card({ id: 'a', estimate: 5 }),
					card({ id: 'b', parent_id: 'a', estimate: 2.5 }),
					card({ id: 'c' })
				]
			},
			{
				id: 'doing',
				board_id: 'board-1',
				title: 'Doing',
				position: 2048,
				created_at: '',
				updated_at: '',
				cards: []
			},
			{
				id: 'done',
				board_id: 'board-1',
				title: 'Done',
				position: 3072,
				created_at: '',
				updated_at: '',
				cards: [card({ id: 'd', estimate: 3, done: true })]
			}
		]);
		expect(result).toEqual([
			{ label: 'Todo', value: 7.5 },
			{ label: 'Doing', value: 0 },
			{ label: 'Done', value: 3 }
		]);
	});
});

describe('limitChartSeries', () => {
	it('keeps the top 8 values and aggregates the rest into Other', () => {
		const series = Array.from({ length: 11 }, (_, index) => ({
			label: `Col ${index + 1}`,
			value: index + 1
		}));
		const limited = limitChartSeries(series);
		expect(limited).toHaveLength(9);
		expect(limited.slice(0, 8).map((item) => item.value)).toEqual([11, 10, 9, 8, 7, 6, 5, 4]);
		expect(limited[8]).toEqual({ label: 'Other', value: 1 + 2 + 3 });
		expect(limited.reduce((sum, item) => sum + item.value, 0)).toBe(
			series.reduce((sum, item) => sum + item.value, 0)
		);
	});

	it('leaves small series unchanged', () => {
		const series = [
			{ label: 'Todo', value: 2 },
			{ label: 'Done', value: 1 }
		];
		expect(limitChartSeries(series)).toEqual(series);
	});
});

function columnsFixture(): ColumnView[] {
	return [
		{
			id: 'column-1',
			board_id: 'board-1',
			title: 'Todo',
			position: 1024,
			cards: [],
			created_at: '',
			updated_at: ''
		}
	];
}

describe('columnPointStats', () => {
	it('returns points and completion totals per board column', () => {
		const result = columnPointStats([
			{
				...columnsFixture()[0],
				id: 'todo',
				title: 'Todo',
				cards: [
					card({ id: 'a', estimate: 5, done: true }),
					card({ id: 'b', parent_id: 'a', estimate: 2 })
				]
			},
			{
				...columnsFixture()[0],
				id: 'doing',
				title: 'Doing',
				cards: [card({ id: 'c', estimate: 3 })]
			},
			{
				...columnsFixture()[0],
				id: 'empty',
				title: 'Empty',
				cards: []
			}
		]);
		expect(result).toEqual([
			{ key: 'todo', label: 'Todo', total: 7, completed: 5, remaining: 2 },
			{ key: 'doing', label: 'Doing', total: 3, completed: 0, remaining: 3 },
			{ key: 'empty', label: 'Empty', total: 0, completed: 0, remaining: 0 }
		]);
	});
});

describe('boardPointStats', () => {
	it('groups points and completed/remaining totals by board prefix', () => {
		const columns = [
			{
				...columnsFixture()[0],
				title: 'Alpha · Todo',
				cards: [card({ id: 'a', estimate: 5 }), card({ id: 'b', estimate: 2, done: true })]
			},
			{
				...columnsFixture()[0],
				id: 'col-b',
				title: 'Beta · Todo',
				cards: [card({ id: 'c', estimate: 3 })]
			}
		];
		expect(boardPointStats(columns)).toEqual([
			{ key: 'Alpha', label: 'Alpha', total: 7, completed: 2, remaining: 5 },
			{ key: 'Beta', label: 'Beta', total: 3, completed: 0, remaining: 3 }
		]);
		expect(boardPointStats(columnsFixture(), 'Roadmap')).toEqual([
			{ key: 'Roadmap', label: 'Roadmap', total: 0, completed: 0, remaining: 0 }
		]);
	});
});
