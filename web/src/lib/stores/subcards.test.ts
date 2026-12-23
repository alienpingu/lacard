import { describe, expect, it } from 'vitest';

import { readSubcardsCollapsed } from './board.svelte';

function storage(value: string | null): Pick<Storage, 'getItem'> {
	return { getItem: () => value };
}

describe('subcards default preference', () => {
	it('hides subcards by default and keeps an explicit preference', () => {
		expect(readSubcardsCollapsed('board', storage(null))).toBe(true);
		expect(readSubcardsCollapsed('board', storage('1'))).toBe(true);
		expect(readSubcardsCollapsed('board', storage('0'))).toBe(false);
		expect(readSubcardsCollapsed('board', null)).toBe(true);
	});
});
