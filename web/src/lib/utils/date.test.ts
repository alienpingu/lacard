import { describe, expect, it } from 'vitest';

import { dueState, fromDateTimeLocal, toDateTimeLocal } from './date';

const now = new Date('2026-12-07T12:00:00Z');

describe('dueState', () => {
	it('classifies overdue, today, upcoming, done, and none', () => {
		expect(
			dueState({ due_at: new Date(now.getTime() - 2 * 3600_000).toISOString(), done: false }, now)
		).toBe('overdue');
		expect(dueState({ due_at: now.toISOString(), done: false }, now)).toBe('today');
		expect(
			dueState({ due_at: new Date(now.getTime() + 48 * 3600_000).toISOString(), done: false }, now)
		).toBe('upcoming');
		expect(dueState({ due_at: now.toISOString(), done: true }, now)).toBe('done');
		expect(dueState({ due_at: null, done: false }, now)).toBe('none');
	});
});

describe('datetime-local conversion', () => {
	it('round-trips an instant', () => {
		const iso = '2026-12-07T12:34:00.000Z';
		const local = toDateTimeLocal(iso);
		expect(local).not.toBe('');
		expect(fromDateTimeLocal(local)).toBe(iso);
	});

	it('treats an empty value as no date', () => {
		expect(fromDateTimeLocal('')).toBeUndefined();
	});
});
