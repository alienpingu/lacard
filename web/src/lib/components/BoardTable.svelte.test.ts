import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';

import { goto } from '$app/navigation';
import type { Card, ColumnView, Tag } from '$lib/api/types';
import type { BoardStore } from '$lib/stores/board.svelte';

import { TagColor } from '@oicl/openbridge-webcomponents/dist/components/tag/tag.js';
import {
	ObcTableCellType,
	type ObcTableRow
} from '@oicl/openbridge-webcomponents/dist/components/table/table.js';

import BoardTable from './BoardTable.svelte';

vi.mock('$app/navigation', () => ({ goto: vi.fn(async () => {}) }));

function tag(id: string, name: string, color: string): Tag {
	return {
		id,
		board_id: 'board',
		name,
		color,
		created_at: ''
	};
}

function card(id: string, title: string, overrides: Partial<Card> = {}): Card {
	return {
		id,
		board_id: 'board',
		title,
		description: '',
		position: 1024,
		descendant_estimate: 0,
		descendant_count: 0,
		comment_count: 0,
		done: false,
		blocked: false,
		created_by: 'user',
		created_at: '',
		updated_at: '',
		...overrides
	};
}

function boardStore(): BoardStore {
	return {
		boardId: 'board',
		member: (id: string | null | undefined) =>
			id === 'user-1' ? { user_id: 'user-1', display_name: 'Alice' } : undefined,
		updateCard: vi.fn(async () => {})
	} as unknown as BoardStore;
}

describe('BoardTable', () => {
	it('renders an OpenBridge table with sortable columns, tag cells and collapsible sub-cards', async () => {
		const child = card('child', 'Child card', { parent_id: 'parent' });
		const parent = card('parent', 'Parent card', {
			assignee_id: 'user-1',
			estimate: 5,
			children: [child],
			descendant_count: 1,
			descendant_estimate: 2,
			tags: [tag('t1', 'LaCard', '#36b37e'), tag('t2', 'Urgent', '#ff5630')]
		});
		const columns: ColumnView[] = [
			{
				id: 'column',
				board_id: 'board',
				title: 'Todo',
				position: 1024,
				cards: [parent],
				created_at: '',
				updated_at: ''
			}
		];

		const screen = await render(BoardTable, {
			props: { columns },
			context: new Map([['board', boardStore()]])
		});

		const table = screen.container.querySelector('obc-table') as HTMLElement & {
			data: ObcTableRow[];
			columns: { key: string; sortable?: boolean }[];
			narrowHeader: boolean;
		};
		expect(table).not.toBeNull();

		await expect.poll(() => table.data.length).toBe(2);
		expect(table.narrowHeader).toBe(true);
		expect(table.columns.find((column) => column.key === 'title')?.sortable).toBe(true);
		expect(table.columns.find((column) => column.key === 'comments')?.sortable).toBe(true);

		const parentRow = table.data.find((row) => row.id === 'parent')!;
		expect(parentRow.assignee).toMatchObject({ type: ObcTableCellType.Regular, text: 'Alice' });
		expect(parentRow.estimate).toMatchObject({ align: 'right', text: '5 pt' });
		expect(parentRow.tags).toMatchObject({
			type: ObcTableCellType.Tag,
			tags: [
				{ id: 't1', label: 'LaCard', color: TagColor.green },
				{ id: 't2', label: 'Urgent', color: TagColor.red }
			]
		});

		table.dispatchEvent(new CustomEvent('row-click', { detail: { row: parentRow } }));
		await expect.poll(() => vi.mocked(goto).mock.calls.length).toBe(1);
		expect(goto).toHaveBeenCalledWith('/b/board/c/parent');

		table.dispatchEvent(
			new CustomEvent('expand-toggle', { detail: { rowId: 'parent', expanded: false } })
		);
		await expect.poll(() => table.data.length).toBe(1);
		expect(table.data[0].expanded).toBe(false);

		table.dispatchEvent(
			new CustomEvent('expand-toggle', { detail: { rowId: 'parent', expanded: true } })
		);
		await expect.poll(() => table.data.length).toBe(2);
	});
});
