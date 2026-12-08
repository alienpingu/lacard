import { describe, expect, it } from 'vitest';

import type { Card } from '../api/types';
import { moveTargetFor, sameCardOrder } from './dnd';

function card(id: string): Card {
	return {
		id,
		board_id: 'board',
		title: id,
		description: '',
		position: 0,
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

describe('moveTargetFor', () => {
	it('anchors to the next card when dropped at the top', () => {
		const items = [card('a'), card('b'), card('c')];

		expect(moveTargetFor(items, 'a')).toEqual({ before_id: 'b' });
	});

	it('anchors to the previous card when dropped at the bottom', () => {
		const items = [card('a'), card('b'), card('c')];

		expect(moveTargetFor(items, 'c')).toEqual({ after_id: 'b' });
	});

	it('anchors to the next card when dropped in the middle', () => {
		const items = [card('a'), card('b'), card('c')];

		expect(moveTargetFor(items, 'b')).toEqual({ before_id: 'c' });
	});

	it('appends when the destination list only contains the moved card', () => {
		expect(moveTargetFor([card('a')], 'a')).toEqual({});
	});

	it('returns null when the moved card is not in the list', () => {
		expect(moveTargetFor([card('a'), card('b')], 'c')).toBeNull();
	});
});

describe('sameCardOrder', () => {
	it('matches identical lists regardless of card contents', () => {
		expect(sameCardOrder([card('a'), card('b')], [card('a'), card('b')])).toBe(true);
	});

	it('rejects lists with a different order', () => {
		expect(sameCardOrder([card('a'), card('b')], [card('b'), card('a')])).toBe(false);
	});

	it('rejects lists with a different length', () => {
		expect(sameCardOrder([card('a')], [card('a'), card('b')])).toBe(false);
	});

	it('treats a missing list as empty', () => {
		expect(sameCardOrder([], null)).toBe(true);
		expect(sameCardOrder([card('a')], undefined)).toBe(false);
	});
});
