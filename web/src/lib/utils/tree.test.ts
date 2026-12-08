import { describe, expect, it } from 'vitest';

import type { Card, ColumnView, Tag } from '../api/types';

import {
	blockingCandidates,
	descendantCount,
	descendantEstimate,
	estimateTotal,
	filterColumns,
	findCardInColumns,
	flattenCards,
	hasActiveFilters,
	noFilters
} from './tree';

const now = new Date('2026-12-07T12:00:00Z');

const tag: Tag = {
	id: 'tag-1',
	board_id: 'board-1',
	name: 'bug',
	color: '#ff0000',
	created_at: '2026-12-01T00:00:00.000Z'
};

function card(overrides: Partial<Card> = {}): Card {
	return {
		id: 'card-1',
		board_id: 'board-1',
		title: 'Parent',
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

const child = card({ id: 'child-1', title: 'Child', parent_id: 'card-1', tags: [tag] });
const parent = card({
	children: [child],
	assignee_id: 'user-1',
	due_at: new Date(now.getTime() - 2 * 3600_000).toISOString()
});
const other = card({
	id: 'card-2',
	title: 'Other',
	tags: [tag],
	due_at: new Date(now.getTime() + 48 * 3600_000).toISOString()
});

function columns(): ColumnView[] {
	return [
		{
			id: 'column-1',
			board_id: 'board-1',
			title: 'Todo',
			position: 1024,
			created_at: '2026-12-01T00:00:00.000Z',
			updated_at: '2026-12-01T00:00:00.000Z',
			cards: [parent, other]
		}
	];
}

describe('filterColumns', () => {
	it('keeps a parent when a child matches the search', () => {
		const filtered = filterColumns(columns(), { ...noFilters, query: 'child' }, now);
		const cards = filtered[0]?.cards ?? [];
		expect(cards).toHaveLength(1);
		expect(cards[0]?.id).toBe('card-1');
		expect(cards[0]?.children?.map((item) => item.id)).toEqual(['child-1']);
	});

	it('filters by assignee and keeps the full children list', () => {
		const filtered = filterColumns(columns(), { ...noFilters, assignee: 'user-1' }, now);
		const cards = filtered[0]?.cards ?? [];
		expect(cards.map((item) => item.id)).toEqual(['card-1']);
		expect(cards[0]?.children).toHaveLength(1);
	});

	it('filters by tag across the tree', () => {
		const filtered = filterColumns(columns(), { ...noFilters, tag: 'tag-1' }, now);
		const cards = filtered[0]?.cards ?? [];
		expect(cards.map((item) => item.id)).toEqual(['card-1', 'card-2']);
		expect(cards[0]?.children?.map((item) => item.id)).toEqual(['child-1']);
	});

	it('filters by due state', () => {
		const filtered = filterColumns(columns(), { ...noFilters, due: 'overdue' }, now);
		const cards = filtered[0]?.cards ?? [];
		expect(cards.map((item) => item.id)).toEqual(['card-1']);
	});
});

describe('findCardInColumns', () => {
	it('finds nested cards', () => {
		expect(findCardInColumns(columns(), 'child-1')?.title).toBe('Child');
		expect(findCardInColumns(columns(), 'missing')).toBeNull();
	});
});

describe('flattenCards', () => {
	it('returns top-level and nested cards with depth', () => {
		expect(flattenCards(columns()).map((item) => [item.card.id, item.depth])).toEqual([
			['card-1', 0],
			['child-1', 1],
			['card-2', 0]
		]);
	});
});

describe('estimate rollups', () => {
	it('adds the parent estimate and every descendant estimate', () => {
		const grandchild = card({ id: 'grandchild', title: 'Grandchild', estimate: 2 });
		const childA = card({
			id: 'child-a',
			title: 'Child A',
			estimate: 4,
			children: [grandchild]
		});
		const childB = card({ id: 'child-b', title: 'Child B', estimate: 4 });
		const parentCard = card({ id: 'parent', estimate: 8, children: [childA, childB] });

		expect(descendantEstimate(parentCard)).toBe(10);
		expect(estimateTotal(parentCard)).toBe(18);
		expect(descendantCount(parentCard)).toBe(3);
	});

	it('uses API rollups when present', () => {
		const parentCard = card({
			estimate: 8,
			descendant_estimate: 8,
			descendant_count: 2,
			children: [card({ id: 'a', estimate: 4 }), card({ id: 'b', estimate: 4 })]
		});
		expect(estimateTotal(parentCard)).toBe(16);
		expect(descendantCount(parentCard)).toBe(2);
	});
});

describe('blockingCandidates', () => {
	it('excludes the current card and candidates that would create a cycle', () => {
		const current = card({ id: 'a', title: 'A' });
		const directlyBlocked = card({ id: 'b', title: 'B', blocked_by_card_id: 'a' });
		const indirectlyBlocked = card({ id: 'c', title: 'C', blocked_by_card_id: 'b' });
		const free = card({ id: 'd', title: 'D' });
		const tree = [
			{
				...columns()[0],
				cards: [current, directlyBlocked, indirectlyBlocked, free]
			}
		];
		expect(blockingCandidates(tree, 'a').map((item) => item.card.id)).toEqual(['d']);
	});
});

describe('hasActiveFilters', () => {
	it('detects an active filter', () => {
		expect(hasActiveFilters(noFilters)).toBe(false);
		expect(hasActiveFilters({ ...noFilters, due: 'week' })).toBe(true);
	});
});
