import { describe, expect, it } from 'vitest';

import type { Board, Snapshot } from '$lib/api/types';

import { mergeSpaceColumns, mergeSpaceMembers } from './spaceViews';

function board(id: string, name: string): Board {
	return {
		id,
		name,
		version: 1,
		role: 'owner',
		created_at: '',
		updated_at: ''
	};
}

function snapshot(boardId: string, title: string): Snapshot {
	return {
		board: { ...board(boardId, boardId), created_at: '', updated_at: '' },
		card_count: 1,
		truncated: false,
		tags: [],
		custom_fields: [],
		archived_cards: [],
		columns: [
			{
				id: `${boardId}-column`,
				board_id: boardId,
				title,
				position: 1024,
				cards: [],
				created_at: '',
				updated_at: ''
			}
		],
		members: [
			{
				user_id: 'u1',
				email: 'alice@example.com',
				display_name: 'Alice',
				role: 'owner',
				joined_at: ''
			}
		]
	};
}

describe('space aggregate helpers', () => {
	it('merges columns across boards with board-prefixed titles', () => {
		const columns = mergeSpaceColumns([board('b1', 'Alpha'), board('b2', 'Beta')], {
			b1: snapshot('b1', 'Todo'),
			b2: snapshot('b2', 'Doing')
		});
		expect(columns.map((column) => column.title)).toEqual(['Alpha · Todo', 'Beta · Doing']);
	});

	it('deduplicates members across board snapshots', () => {
		const members = mergeSpaceMembers({
			b1: snapshot('b1', 'Todo'),
			b2: snapshot('b2', 'Todo')
		});
		expect(members).toHaveLength(1);
		expect(members[0].display_name).toBe('Alice');
	});
});
