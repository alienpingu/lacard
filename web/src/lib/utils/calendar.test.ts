import { describe, expect, it } from 'vitest';

import type { Card, ColumnView } from '$lib/api/types';

import {
	addDays,
	addMonths,
	countUndated,
	createCalendarItems,
	dateKey,
	endOfWeek,
	formatRangeLabel,
	layoutBars,
	layoutDayEvents,
	layoutMonth,
	monthWeeks,
	startOfWeek
} from './calendar';

function card(overrides: Partial<Card> = {}): Card {
	return {
		id: 'card',
		board_id: 'board',
		title: 'Card',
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

function column(cards: Card[]): ColumnView {
	return {
		id: 'column',
		board_id: 'board',
		title: 'Todo',
		position: 1024,
		cards,
		created_at: '',
		updated_at: ''
	};
}

describe('calendar date helpers', () => {
	it('starts weeks on Monday', () => {
		expect(dateKey(startOfWeek(new Date(2026, 0, 15)))).toBe('2026-01-12');
		expect(dateKey(endOfWeek(new Date(2026, 0, 15)))).toBe('2026-01-18');
	});

	it('keeps month anchors inside short months', () => {
		expect(dateKey(addMonths(new Date(2026, 0, 31), 1))).toBe('2026-02-28');
		expect(dateKey(addMonths(new Date(2026, 2, 31), -1))).toBe('2026-02-28');
	});

	it('covers a month with leading and trailing days', () => {
		const weeks = monthWeeks(new Date(2026, 0, 15));
		expect(weeks).toHaveLength(5);
		expect(dateKey(weeks[0][0])).toBe('2025-12-29');
		expect(dateKey(weeks[4][6])).toBe('2026-02-01');
	});

	it('formats view titles', () => {
		expect(formatRangeLabel('month', new Date(2026, 0, 15))).toBe('January 2026');
		expect(formatRangeLabel('week', new Date(2026, 0, 15))).toBe('Jan 12 – 18, 2026');
		expect(formatRangeLabel('day', new Date(2026, 0, 15))).toBe('Thursday, January 15, 2026');
	});
});

describe('createCalendarItems', () => {
	it('maps due-only cards to a timed point', () => {
		const items = createCalendarItems([
			column([card({ due_at: new Date(2026, 0, 15, 9, 30).toISOString() })])
		]);

		expect(items).toHaveLength(1);
		expect(items[0].allDay).toBe(false);
		expect(items[0].start.getTime()).toBe(items[0].end.getTime());
	});

	it('uses the start date when there is no due date', () => {
		const items = createCalendarItems([
			column([card({ start_at: new Date(2026, 0, 12, 8, 0).toISOString() })])
		]);

		expect(items[0].startKey).toBe('2026-01-12');
		expect(items[0].allDay).toBe(false);
	});

	it('keeps same-day start and due as a timed event', () => {
		const items = createCalendarItems([
			column([
				card({
					start_at: new Date(2026, 0, 12, 9, 0).toISOString(),
					due_at: new Date(2026, 0, 12, 11, 0).toISOString()
				})
			])
		]);

		expect(items[0].allDay).toBe(false);
		expect(items[0].end.getHours()).toBe(11);
	});

	it('turns multi-day cards into spanning bars', () => {
		const items = createCalendarItems([
			column([
				card({
					start_at: new Date(2026, 0, 12, 10, 0).toISOString(),
					due_at: new Date(2026, 0, 14, 12, 0).toISOString()
				})
			])
		]);

		expect(items[0].allDay).toBe(true);
		expect(items[0].startKey).toBe('2026-01-12');
		expect(items[0].endKey).toBe('2026-01-14');
	});

	it('treats a midnight-only due date as all-day', () => {
		const items = createCalendarItems([
			column([card({ due_at: new Date(2026, 0, 15, 0, 0).toISOString() })])
		]);

		expect(items[0].allDay).toBe(true);
	});

	it('clamps an end before the start', () => {
		const items = createCalendarItems([
			column([
				card({
					start_at: new Date(2026, 0, 15, 12, 0).toISOString(),
					due_at: new Date(2026, 0, 15, 9, 0).toISOString()
				})
			])
		]);

		expect(items[0].end.getTime()).toBe(items[0].start.getTime());
	});

	it('skips invalid dates and counts undated cards', () => {
		const columns = [
			column([
				card({ id: 'bad', due_at: 'not-a-date' }),
				card({ id: 'none' }),
				card({ id: 'dated', due_at: new Date(2026, 0, 15, 9, 0).toISOString() })
			])
		];

		expect(createCalendarItems(columns).map((item) => item.card.id)).toEqual(['dated']);
		expect(countUndated(columns)).toBe(2);
	});

	it('does not mark an all-day card due today as overdue', () => {
		const items = createCalendarItems(
			[
				column([
					card({
						due_at: new Date(2026, 0, 15, 0, 0).toISOString()
					})
				])
			],
			new Date(2026, 0, 15, 12, 0)
		);

		expect(items[0].allDay).toBe(true);
		expect(items[0].overdue).toBe(false);
	});

	it('carries the first tag color and overdue state', () => {
		const items = createCalendarItems(
			[
				column([
					card({
						due_at: new Date(2026, 0, 10, 9, 0).toISOString(),
						tags: [
							{
								id: 'tag',
								board_id: 'board',
								name: 'Bug',
								color: '#ff5630',
								created_at: ''
							}
						]
					})
				])
			],
			new Date(2026, 0, 15)
		);

		expect(items[0].color).toBe('#ff5630');
		expect(items[0].overdue).toBe(true);
	});
});

describe('layoutBars', () => {
	it('clamps a span to the week and marks continuations', () => {
		const items = createCalendarItems([
			column([
				card({
					start_at: new Date(2026, 0, 5, 9, 0).toISOString(),
					due_at: new Date(2026, 0, 14, 12, 0).toISOString()
				})
			])
		]);

		const layout = layoutBars(items, new Date(2026, 0, 12), 7);
		expect(layout.segments).toHaveLength(1);
		expect(layout.segments[0].colStart).toBe(0);
		expect(layout.segments[0].colSpan).toBe(3);
		expect(layout.segments[0].continuesBefore).toBe(true);
		expect(layout.segments[0].continuesAfter).toBe(false);
	});

	it('stacks overlapping spans into lanes and reports overflow', () => {
		const items = createCalendarItems([
			column([
				card({
					id: 'a',
					start_at: new Date(2026, 0, 12, 0, 0).toISOString(),
					due_at: new Date(2026, 0, 14, 0, 0).toISOString()
				}),
				card({
					id: 'b',
					start_at: new Date(2026, 0, 13, 0, 0).toISOString(),
					due_at: new Date(2026, 0, 15, 0, 0).toISOString()
				}),
				card({
					id: 'c',
					start_at: new Date(2026, 0, 14, 0, 0).toISOString(),
					due_at: new Date(2026, 0, 16, 0, 0).toISOString()
				})
			])
		]);

		const layout = layoutBars(items, new Date(2026, 0, 12), 7, 2);
		expect(layout.segments.map((segment) => segment.lane)).toEqual([0, 1]);
		expect(layout.overflow.map((item) => item.card.id)).toEqual(['c']);
	});
});

describe('layoutMonth', () => {
	it('splits a long bar across week rows and fills the day popover list', () => {
		const items = createCalendarItems([
			column([
				card({
					id: 'long',
					start_at: new Date(2026, 0, 9, 9, 0).toISOString(),
					due_at: new Date(2026, 0, 16, 12, 0).toISOString()
				})
			])
		]);

		const weeks = layoutMonth(items, new Date(2026, 0, 15), new Date(2026, 0, 15));
		const first = weeks[1].days.find((day) => day.key === '2026-01-09');
		const second = weeks[2].days.find((day) => day.key === '2026-01-12');

		expect(first?.all.map((item) => item.card.id)).toEqual(['long']);
		expect(second?.all.map((item) => item.card.id)).toEqual(['long']);
		expect(weeks[2].bars.segments[0].continuesBefore).toBe(true);
	});

	it('includes bars that did not fit a lane in the day popover set', () => {
		const items = createCalendarItems([
			column([
				card({
					id: 'a',
					start_at: new Date(2026, 0, 12, 0, 0).toISOString(),
					due_at: new Date(2026, 0, 16, 0, 0).toISOString()
				}),
				card({
					id: 'b',
					start_at: new Date(2026, 0, 13, 0, 0).toISOString(),
					due_at: new Date(2026, 0, 15, 0, 0).toISOString()
				}),
				card({
					id: 'c',
					start_at: new Date(2026, 0, 14, 0, 0).toISOString(),
					due_at: new Date(2026, 0, 16, 0, 0).toISOString()
				})
			])
		]);

		const day = layoutMonth(items, new Date(2026, 0, 15), new Date(2026, 0, 15), 1)[2].days.find(
			(entry) => entry.key === '2026-01-14'
		);

		expect(day?.all.map((item) => item.card.id)).toEqual(['a', 'b', 'c']);
		expect(day?.overflow.map((item) => item.card.id)).toEqual(['b', 'c']);
	});

	it('keeps three timed chips and moves the rest to overflow', () => {
		const cards = Array.from({ length: 5 }, (_, index) =>
			card({
				id: `c${index}`,
				due_at: new Date(2026, 0, 15, 9 + index, 0).toISOString()
			})
		);
		const items = createCalendarItems([column(cards)]);
		const day = layoutMonth(items, new Date(2026, 0, 15))[2].days.find(
			(entry) => entry.key === '2026-01-15'
		);

		expect(day?.timed).toHaveLength(3);
		expect(day?.overflow.map((item) => item.card.id)).toEqual(['c3', 'c4']);
		expect(day?.total).toBe(5);
	});
});

describe('layoutDayEvents', () => {
	it('gives concurrent events their own columns', () => {
		const items = createCalendarItems([
			column([
				card({
					id: 'a',
					start_at: new Date(2026, 0, 15, 9, 0).toISOString(),
					due_at: new Date(2026, 0, 15, 11, 0).toISOString()
				}),
				card({
					id: 'b',
					start_at: new Date(2026, 0, 15, 9, 30).toISOString(),
					due_at: new Date(2026, 0, 15, 10, 30).toISOString()
				}),
				card({
					id: 'c',
					start_at: new Date(2026, 0, 15, 10, 0).toISOString(),
					due_at: new Date(2026, 0, 15, 11, 0).toISOString()
				})
			])
		]);

		const events = layoutDayEvents(items, new Date(2026, 0, 15));
		expect(events.map((event) => event.col)).toEqual([0, 1, 2]);
		expect(events.every((event) => event.cols === 3)).toBe(true);
	});

	it('does not squeeze a separate afternoon cluster', () => {
		const items = createCalendarItems([
			column([
				card({
					id: 'morning',
					start_at: new Date(2026, 0, 15, 9, 0).toISOString(),
					due_at: new Date(2026, 0, 15, 10, 0).toISOString()
				}),
				card({
					id: 'afternoon',
					start_at: new Date(2026, 0, 15, 15, 0).toISOString(),
					due_at: new Date(2026, 0, 15, 16, 0).toISOString()
				})
			])
		]);

		const events = layoutDayEvents(items, new Date(2026, 0, 15));
		expect(events.map((event) => event.cols)).toEqual([1, 1]);
	});

	it('adds a minimum duration to zero-length events', () => {
		const items = createCalendarItems([
			column([card({ due_at: new Date(2026, 0, 15, 9, 30).toISOString() })])
		]);

		const [event] = layoutDayEvents(items, new Date(2026, 0, 15));
		expect(event.endMin - event.startMin).toBe(1);
	});
});

describe('navigation helpers', () => {
	it('adds days without mutating the input', () => {
		const anchor = new Date(2026, 0, 15);
		expect(dateKey(addDays(anchor, 7))).toBe('2026-01-22');
		expect(dateKey(anchor)).toBe('2026-01-15');
	});
});
