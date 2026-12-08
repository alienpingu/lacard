import { describe, expect, it } from 'vitest';

import type { Card, ColumnView, Member } from '../api/types';

import { boardStats } from './stats';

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
