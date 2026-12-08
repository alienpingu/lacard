import { describe, expect, it } from 'vitest';

import { nextSyncAction } from './version';

describe('nextSyncAction', () => {
	it('ignores stale and duplicate versions', () => {
		expect(nextSyncAction(5, 5)).toBe('ignore');
		expect(nextSyncAction(5, 4)).toBe('ignore');
		expect(nextSyncAction(5, Number.NaN)).toBe('ignore');
	});

	it('debounces the next version', () => {
		expect(nextSyncAction(5, 6)).toBe('sync');
	});

	it('resyncs immediately after a gap', () => {
		expect(nextSyncAction(5, 7)).toBe('sync-now');
		expect(nextSyncAction(5, 99)).toBe('sync-now');
	});
});
