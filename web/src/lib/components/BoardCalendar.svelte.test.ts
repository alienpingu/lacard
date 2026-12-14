import { userEvent } from 'vitest/browser';
import { describe, expect, it } from 'vitest';
import { render } from 'vitest-browser-svelte';

import type { Card, ColumnView } from '$lib/api/types';
import type { BoardStore } from '$lib/stores/board.svelte';

import BoardCalendar from './BoardCalendar.svelte';

function card(id: string, title: string, due: Date): Card {
	return {
		id,
		board_id: 'b1',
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
		due_at: due.toISOString()
	};
}

function column(cards: Card[]): ColumnView {
	return {
		id: 'column',
		board_id: 'b1',
		title: 'Todo',
		position: 1024,
		cards,
		created_at: '',
		updated_at: ''
	};
}

function boardStore(view: 'month' | 'week' | 'day' = 'month'): BoardStore {
	return {
		boardId: 'b1',
		calendarView: view,
		calendarAnchor: new Date(2026, 0, 15)
	} as unknown as BoardStore;
}

describe('BoardCalendar', () => {
	it('renders cards on the month grid as links', async () => {
		const screen = await render(BoardCalendar, {
			props: { columns: [column([card('c1', 'Ship calendar', new Date(2026, 0, 15, 9, 0))])] },
			context: new Map([['board', boardStore()]])
		});

		await expect.poll(() => screen.container.querySelector('a[href="/b/b1/c/c1"]')).not.toBeNull();
		const link = screen.container.querySelector<HTMLAnchorElement>('a[href="/b/b1/c/c1"]');

		expect(screen.container.textContent).toContain('Ship calendar');
		expect(screen.container.textContent).toContain('January 2026');
		expect(link).not.toBeNull();
	});

	it('opens the day popover for events beyond the visible chips', async () => {
		const cards = Array.from({ length: 5 }, (_, index) =>
			card(`c${index}`, `Card ${index}`, new Date(2026, 0, 15, 9 + index, 0))
		);
		const screen = await render(BoardCalendar, {
			props: { columns: [column(cards)] },
			context: new Map([['board', boardStore()]])
		});

		await expect.poll(() => screen.container.querySelector('[data-calendar-more]')).not.toBeNull();
		const more = screen.container.querySelector<HTMLButtonElement>('[data-calendar-more]');

		await userEvent.click(more!);

		await expect.poll(() => screen.container.querySelectorAll('.popover a').length).toBe(5);
		expect(screen.container.querySelector('[data-calendar-popover]')?.textContent).toContain(
			'Card 4'
		);
	});

	it('renders the week time grid with timed events', async () => {
		const screen = await render(BoardCalendar, {
			props: { columns: [column([card('c1', 'Standup', new Date(2026, 0, 15, 9, 30))])] },
			context: new Map([['board', boardStore('week')]])
		});

		await expect.poll(() => screen.container.querySelector('.time-view')).not.toBeNull();
		expect(screen.container.textContent).toContain('Jan 12 – 18, 2026');
		expect(
			screen.container.querySelector<HTMLAnchorElement>('a[href="/b/b1/c/c1"]')
		).not.toBeNull();
	});

	it('renders a single day column in day view', async () => {
		const screen = await render(BoardCalendar, {
			props: { columns: [column([card('c1', 'Review', new Date(2026, 0, 15, 14, 0))])] },
			context: new Map([['board', boardStore('day')]])
		});

		await expect.poll(() => screen.container.querySelector('.time-view')).not.toBeNull();
		expect(screen.container.textContent).toContain('Thursday, January 15, 2026');
		expect(screen.container.querySelectorAll('.day-column')).toHaveLength(1);
	});
});
