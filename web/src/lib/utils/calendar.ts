import type { Card, ColumnView } from '$lib/api/types';

import { flattenCards } from './tree';

export type CalendarView = 'day' | 'week' | 'month';

/** The OpenBridge calendar starts weeks on Monday. */
export const FIRST_DAY_OF_WEEK = 1;

export type CalendarItem = {
	card: Card;
	columnTitle: string;
	start: Date;
	end: Date;
	startKey: string;
	endKey: string;
	allDay: boolean;
	overdue: boolean;
	color: string | null;
};

export type BarSegment = {
	item: CalendarItem;
	lane: number;
	colStart: number;
	colSpan: number;
	continuesBefore: boolean;
	continuesAfter: boolean;
};

export type BarLayout = {
	segments: BarSegment[];
	lanes: number;
	overflow: CalendarItem[];
};

export type MonthDay = {
	date: Date;
	key: string;
	inMonth: boolean;
	isToday: boolean;
	timed: CalendarItem[];
	overflow: CalendarItem[];
	all: CalendarItem[];
	total: number;
};

export type MonthWeek = {
	start: Date;
	days: MonthDay[];
	bars: BarLayout;
};

export type TimedEvent = {
	item: CalendarItem;
	startMin: number;
	endMin: number;
	col: number;
	cols: number;
};

export function dateKey(date: Date): string {
	const pad = (value: number) => String(value).padStart(2, '0');
	return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}`;
}

export function startOfDay(date: Date): Date {
	return new Date(date.getFullYear(), date.getMonth(), date.getDate());
}

export function addDays(date: Date, amount: number): Date {
	const next = new Date(date);
	next.setDate(next.getDate() + amount);
	return next;
}

export function addMonths(date: Date, amount: number): Date {
	const day = date.getDate();
	const next = new Date(
		date.getFullYear(),
		date.getMonth() + amount,
		1,
		date.getHours(),
		date.getMinutes()
	);
	const lastDay = new Date(next.getFullYear(), next.getMonth() + 1, 0).getDate();
	next.setDate(Math.min(day, lastDay));
	return next;
}

export function isSameDay(a: Date, b: Date): boolean {
	return (
		a.getFullYear() === b.getFullYear() &&
		a.getMonth() === b.getMonth() &&
		a.getDate() === b.getDate()
	);
}

/** Whole calendar days between two dates, independent of DST. */
export function daysBetween(from: Date, to: Date): number {
	const utc = (date: Date) => Date.UTC(date.getFullYear(), date.getMonth(), date.getDate());
	return Math.round((utc(to) - utc(from)) / 86_400_000);
}

export function startOfWeek(date: Date, firstDay: number = FIRST_DAY_OF_WEEK): Date {
	const day = startOfDay(date);
	const offset = (day.getDay() - firstDay + 7) % 7;
	return addDays(day, -offset);
}

export function endOfWeek(date: Date, firstDay: number = FIRST_DAY_OF_WEEK): Date {
	return addDays(startOfWeek(date, firstDay), 6);
}

export function startOfMonth(date: Date): Date {
	return new Date(date.getFullYear(), date.getMonth(), 1);
}

export function endOfMonth(date: Date): Date {
	return new Date(date.getFullYear(), date.getMonth() + 1, 0, 23, 59, 59, 999);
}

/** Week rows covering the month, including leading and trailing days. */
export function monthWeeks(anchor: Date, firstDay: number = FIRST_DAY_OF_WEEK): Date[][] {
	const start = startOfWeek(startOfMonth(anchor), firstDay);
	const end = endOfWeek(endOfMonth(anchor), firstDay);
	const weeks: Date[][] = [];
	for (let cursor = start; cursor.getTime() <= end.getTime(); cursor = addDays(cursor, 7)) {
		weeks.push(Array.from({ length: 7 }, (_, index) => addDays(cursor, index)));
	}
	return weeks;
}

function parseDate(value?: string | null): Date | null {
	if (!value) return null;
	const date = new Date(value);
	return Number.isNaN(date.getTime()) ? null : date;
}

function isMidnight(date: Date): boolean {
	return date.getHours() === 0 && date.getMinutes() === 0;
}

function compareItems(a: CalendarItem, b: CalendarItem): number {
	if (a.allDay !== b.allDay) return a.allDay ? -1 : 1;
	return (
		a.start.getTime() - b.start.getTime() ||
		b.end.getTime() - a.end.getTime() ||
		a.card.title.localeCompare(b.card.title)
	);
}

export function createCalendarItems(columns: ColumnView[], now = new Date()): CalendarItem[] {
	return flattenCards(columns)
		.flatMap(({ card, columnTitle }) => {
			const startAt = parseDate(card.start_at);
			const dueAt = parseDate(card.due_at);
			if (!startAt && !dueAt) return [];

			const start = startAt ?? dueAt!;
			let end = dueAt ?? startAt!;
			if (end.getTime() < start.getTime()) end = new Date(start);

			const allDay = !isSameDay(start, end) || (isMidnight(start) && isMidnight(end));
			const overdue =
				!card.done &&
				dueAt !== null &&
				(allDay ? dateKey(dueAt) < dateKey(now) : dueAt.getTime() < now.getTime());

			return [
				{
					card,
					columnTitle,
					start,
					end,
					startKey: dateKey(start),
					endKey: dateKey(end),
					allDay,
					overdue,
					color: card.tags?.[0]?.color ?? null
				}
			];
		})
		.sort(compareItems);
}

export function countUndated(columns: ColumnView[]): number {
	return flattenCards(columns).filter(
		({ card }) => !parseDate(card.start_at) && !parseDate(card.due_at)
	).length;
}

/**
 * Greedy lane assignment for all-day/duration bars. Segments never overlap in
 * a lane; bars beyond `maxLanes` are reported so the UI can show "+N more".
 */
export function layoutBars(
	items: CalendarItem[],
	start: Date,
	columnCount: number,
	maxLanes = 3
): BarLayout {
	const end = addDays(start, columnCount - 1);
	const startKey = dateKey(start);
	const endKey = dateKey(end);
	const active = items
		.filter((item) => item.allDay && item.startKey <= endKey && item.endKey >= startKey)
		.sort(compareItems);

	const laneEnds: number[] = [];
	const segments: BarSegment[] = [];
	const overflow: CalendarItem[] = [];

	for (const item of active) {
		const colStart = Math.max(0, daysBetween(start, item.start));
		const colEnd = Math.min(columnCount - 1, daysBetween(start, item.end));
		const colSpan = colEnd - colStart + 1;
		let lane = laneEnds.findIndex((lastCol) => lastCol < colStart);
		if (lane === -1) lane = laneEnds.length;

		if (lane >= maxLanes) {
			overflow.push(item);
			continue;
		}

		laneEnds[lane] = colEnd;
		segments.push({
			item,
			lane,
			colStart,
			colSpan,
			continuesBefore: item.startKey < startKey,
			continuesAfter: item.endKey > endKey
		});
	}

	return { segments, lanes: laneEnds.length, overflow };
}

export function layoutMonth(
	items: CalendarItem[],
	anchor: Date,
	now = new Date(),
	maxLanes = 3,
	maxTimed = 3
): MonthWeek[] {
	const weeks = monthWeeks(anchor);
	const month = anchor.getMonth();

	return weeks.map((days) => {
		const start = days[0];
		const bars = layoutBars(items, start, 7, maxLanes);
		const visibleBars = new Map<string, CalendarItem[]>();
		const hiddenBars = new Map<string, CalendarItem[]>();

		for (const segment of bars.segments) {
			for (let index = segment.colStart; index < segment.colStart + segment.colSpan; index += 1) {
				const key = dateKey(days[index]);
				const list = visibleBars.get(key) ?? [];
				list.push(segment.item);
				visibleBars.set(key, list);
			}
		}

		for (const item of bars.overflow) {
			const from = Math.max(0, daysBetween(start, item.start));
			const to = Math.min(6, daysBetween(start, item.end));
			for (let index = from; index <= to; index += 1) {
				const key = dateKey(days[index]);
				const list = hiddenBars.get(key) ?? [];
				list.push(item);
				hiddenBars.set(key, list);
			}
		}

		const dayModels = days.map((date) => {
			const key = dateKey(date);
			const timed = items
				.filter((item) => !item.allDay && isSameDay(item.start, date))
				.sort(compareItems);
			const all = [...(visibleBars.get(key) ?? []), ...(hiddenBars.get(key) ?? []), ...timed].sort(
				compareItems
			);
			const overflow = [...(hiddenBars.get(key) ?? []), ...timed.slice(maxTimed)];

			return {
				date,
				key,
				inMonth: date.getMonth() === month,
				isToday: isSameDay(date, now),
				timed: timed.slice(0, maxTimed),
				overflow,
				all,
				total: all.length
			};
		});

		return { start, days: dayModels, bars };
	});
}

/**
 * Positions timed events for one day. Events that overlap transitively form a
 * cluster and share the cluster's column count, so a busy morning does not
 * squeeze an empty afternoon.
 */
export function layoutDayEvents(items: CalendarItem[], day: Date): TimedEvent[] {
	const placed: TimedEvent[] = [];
	const events = items
		.filter((item) => !item.allDay && isSameDay(item.start, day))
		.map((item) => {
			const startMin = item.start.getHours() * 60 + item.start.getMinutes();
			const rawEnd = isSameDay(item.end, day)
				? item.end.getHours() * 60 + item.end.getMinutes()
				: 24 * 60;
			return { item, startMin, endMin: Math.min(24 * 60, Math.max(startMin + 1, rawEnd)) };
		})
		.sort((a, b) => a.startMin - b.startMin || b.endMin - a.endMin);

	let cluster: typeof events = [];
	let clusterEnd = -1;

	const flush = () => {
		if (cluster.length === 0) return;
		const columns: number[] = [];
		const assigned = cluster.map((event) => {
			let col = columns.findIndex((end) => end <= event.startMin);
			if (col === -1) {
				col = columns.length;
				columns.push(event.endMin);
			} else {
				columns[col] = event.endMin;
			}
			return { ...event, col };
		});
		const cols = columns.length;
		for (const event of assigned) placed.push({ ...event, cols });
		cluster = [];
		clusterEnd = -1;
	};

	for (const event of events) {
		if (cluster.length > 0 && event.startMin >= clusterEnd) flush();
		cluster.push(event);
		clusterEnd = Math.max(clusterEnd, event.endMin);
	}
	flush();

	return placed;
}

const timeFormatter = new Intl.DateTimeFormat(undefined, {
	hour: '2-digit',
	minute: '2-digit'
});

const monthFormatter = new Intl.DateTimeFormat(undefined, { month: 'short' });
const longMonthFormatter = new Intl.DateTimeFormat(undefined, { month: 'long' });
const dayFormatter = new Intl.DateTimeFormat(undefined, { day: 'numeric' });
const yearFormatter = new Intl.DateTimeFormat(undefined, { year: 'numeric' });
const weekdayFormatter = new Intl.DateTimeFormat(undefined, { weekday: 'short' });
const longWeekdayFormatter = new Intl.DateTimeFormat(undefined, { weekday: 'long' });

function capitalize(value: string): string {
	return value.length === 0 ? value : value[0].toUpperCase() + value.slice(1);
}

export function formatItemTime(item: CalendarItem): string {
	if (item.allDay) return '';
	const start = timeFormatter.format(item.start);
	if (item.end.getTime() === item.start.getTime()) return start;
	return `${start} – ${timeFormatter.format(item.end)}`;
}

export function formatHour(hour: number): string {
	const date = new Date(2000, 0, 1, hour, 0);
	return timeFormatter.format(date);
}

export function formatMonthTitle(date: Date): string {
	return capitalize(`${longMonthFormatter.format(date)} ${yearFormatter.format(date)}`);
}

export function formatDayTitle(date: Date): string {
	return capitalize(
		`${longWeekdayFormatter.format(date)}, ${longMonthFormatter.format(date)} ${dayFormatter.format(
			date
		)}, ${yearFormatter.format(date)}`
	);
}

export function formatWeekday(date: Date): string {
	return weekdayFormatter.format(date);
}

export function formatWeekTitle(date: Date): string {
	const start = startOfWeek(date);
	const end = endOfWeek(date);
	if (start.getMonth() === end.getMonth()) {
		return capitalize(
			`${monthFormatter.format(start)} ${dayFormatter.format(start)} – ${dayFormatter.format(
				end
			)}, ${yearFormatter.format(end)}`
		);
	}
	if (start.getFullYear() === end.getFullYear()) {
		return capitalize(
			`${monthFormatter.format(start)} ${dayFormatter.format(start)} – ${monthFormatter.format(
				end
			)} ${dayFormatter.format(end)}, ${yearFormatter.format(end)}`
		);
	}
	return capitalize(
		`${monthFormatter.format(start)} ${dayFormatter.format(start)}, ${yearFormatter.format(
			start
		)} – ${monthFormatter.format(end)} ${dayFormatter.format(end)}, ${yearFormatter.format(end)}`
	);
}

export function formatRangeLabel(view: CalendarView, anchor: Date): string {
	if (view === 'month') return formatMonthTitle(anchor);
	if (view === 'week') return formatWeekTitle(anchor);
	return formatDayTitle(anchor);
}

export function weekdayLabels(): string[] {
	// 2024-01-07 is a Sunday, so offsets stay stable in every timezone.
	const sunday = new Date(2024, 0, 7);
	return Array.from({ length: 7 }, (_, index) => {
		const day = addDays(sunday, (FIRST_DAY_OF_WEEK + index) % 7);
		return weekdayFormatter.format(day);
	});
}
