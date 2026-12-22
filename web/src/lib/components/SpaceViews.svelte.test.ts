import { describe, expect, it } from 'vitest';
import { render } from 'vitest-browser-svelte';

import type { Board, Card, ColumnView, Snapshot } from '$lib/api/types';

import SpaceViews from './SpaceViews.svelte';

function board(id: string, name: string): Board {
	return { id, name, version: 1, role: 'owner', created_at: '', updated_at: '' };
}

function card(id: string, boardId: string, title: string, due: string): Card {
	return {
		id,
		board_id: boardId,
		title,
		description: '',
		position: 1024,
		descendant_estimate: 0,
		descendant_count: 0,
		comment_count: 0,
		done: false,
		blocked: false,
		created_by: 'u1',
		created_at: '',
		updated_at: '',
		due_at: due
	};
}

function snapshot(boardId: string, cardTitle: string): Snapshot {
	const due = new Date();
	due.setHours(9, 0, 0, 0);
	const column: ColumnView = {
		id: `${boardId}-column`,
		board_id: boardId,
		title: 'Todo',
		position: 1024,
		cards: [card(`${boardId}-card`, boardId, cardTitle, due.toISOString())],
		created_at: '',
		updated_at: ''
	};
	return {
		board: { ...board(boardId, boardId), created_at: '', updated_at: '' },
		card_count: 1,
		truncated: false,
		tags: [],
		custom_fields: [],
		archived_cards: [],
		columns: [column],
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

describe('SpaceViews', () => {
	const boards = [board('b1', 'Alpha'), board('b2', 'Beta')];
	const snapshots = { b1: snapshot('b1', 'Alpha task'), b2: snapshot('b2', 'Beta task') };

	it('shows a merged table with cards from every board', async () => {
		const screen = await render(SpaceViews, { props: { boards, snapshots, view: 'table' } });
		const table = screen.container.querySelector('obc-table') as unknown as HTMLElement & {
			data: { id: string; column: { text?: string } }[];
		};
		await expect.poll(() => table.data.length).toBe(2);
		expect(table.data.map((row) => row.id)).toEqual(['b1-card', 'b2-card']);
		expect(table.data.map((row) => row.column.text)).toEqual(['Alpha · Todo', 'Beta · Todo']);
	});

	it('shows aggregated statistics and a merged calendar', async () => {
		const screen = await render(SpaceViews, { props: { boards, snapshots, view: 'stats' } });
		await expect.poll(() => screen.container.querySelector('.kpi strong')?.textContent).toBe('2');

		await screen.rerender({ view: 'calendar' });
		await expect
			.poll(() => screen.container.querySelector('a[href="/b/b1/c/b1-card"]'))
			.not.toBeNull();
		expect(screen.container.querySelector('a[href="/b/b2/c/b2-card"]')).not.toBeNull();
	});
});
