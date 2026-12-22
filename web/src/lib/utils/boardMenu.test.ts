import { describe, expect, it } from 'vitest';

import { boardMenuOptions } from './boardMenu';

describe('boardMenuOptions', () => {
	it('groups board actions into nested sub-actions for owners', () => {
		const options = boardMenuOptions({
			owner: true,
			showArchived: false,
			subcardsCollapsed: false
		});
		expect(options.map((option) => option.label)).toEqual([
			'Board',
			'View',
			'Import / export',
			'Danger zone'
		]);
		expect(options[0].children?.map((option) => option.value)).toEqual([
			'refresh',
			'copy',
			'rename'
		]);
		expect(options[1].children?.map((option) => option.label)).toEqual([
			'Show archived cards',
			'Collapse sub-cards'
		]);
		expect(options[2].children?.map((option) => option.value)).toEqual([
			'export-json',
			'export-csv',
			'import-json',
			'import-csv'
		]);
		expect(options[3].children?.[0].value).toBe('delete');
	});

	it('hides owner-only actions and reflects current view state for members', () => {
		const options = boardMenuOptions({
			owner: false,
			showArchived: true,
			subcardsCollapsed: true
		});
		expect(options.map((option) => option.value)).toEqual([
			'board-group',
			'view-group',
			'data-group'
		]);
		expect(options[0].children?.map((option) => option.value)).toEqual(['refresh']);
		expect(options[1].children?.map((option) => option.label)).toEqual([
			'Hide archived cards',
			'Expand sub-cards'
		]);
	});
});
