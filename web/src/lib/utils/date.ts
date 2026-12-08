export type DueState = 'overdue' | 'today' | 'upcoming' | 'done' | 'none';

type Dated = {
	due_at?: string | null;
	done: boolean;
};

export function isSameDay(a: Date, b: Date): boolean {
	return (
		a.getFullYear() === b.getFullYear() &&
		a.getMonth() === b.getMonth() &&
		a.getDate() === b.getDate()
	);
}

export function dueState(card: Dated, now = new Date()): DueState {
	if (!card.due_at) return 'none';
	if (card.done) return 'done';

	const due = new Date(card.due_at);
	if (Number.isNaN(due.getTime())) return 'none';
	if (due.getTime() < now.getTime()) return 'overdue';
	if (isSameDay(due, now)) return 'today';
	return 'upcoming';
}

const dueFormatter = new Intl.DateTimeFormat(undefined, {
	month: 'short',
	day: 'numeric',
	hour: '2-digit',
	minute: '2-digit'
});

const shortFormatter = new Intl.DateTimeFormat(undefined, {
	month: 'short',
	day: 'numeric'
});

const yearFormatter = new Intl.DateTimeFormat(undefined, {
	month: 'short',
	day: 'numeric',
	year: 'numeric'
});

export function formatDue(iso: string): string {
	const date = new Date(iso);
	if (Number.isNaN(date.getTime())) return '';
	return date.getFullYear() === new Date().getFullYear()
		? dueFormatter.format(date)
		: yearFormatter.format(date);
}

export function formatDueShort(iso: string): string {
	const date = new Date(iso);
	if (Number.isNaN(date.getTime())) return '';
	return date.getFullYear() === new Date().getFullYear()
		? shortFormatter.format(date)
		: yearFormatter.format(date);
}

export function dueLabel(card: Dated): string {
	switch (dueState(card)) {
		case 'overdue':
			return 'Overdue';
		case 'today':
			return 'Today';
		case 'upcoming':
			return formatDueShort(card.due_at as string);
		default:
			return '';
	}
}

export function dueWithinWeek(iso: string, now = new Date()): boolean {
	const due = new Date(iso);
	if (Number.isNaN(due.getTime())) return false;
	return due.getTime() - now.getTime() <= 7 * 24 * 60 * 60 * 1000;
}

const estimateFormatter = new Intl.NumberFormat(undefined, {
	maximumFractionDigits: 2
});

export function formatEstimate(value: number): string {
	return estimateFormatter.format(value);
}

export function dateKey(date: Date): string {
	const pad = (value: number) => String(value).padStart(2, '0');
	return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}`;
}

const relativeFormatter = new Intl.RelativeTimeFormat(undefined, { numeric: 'auto' });

export function formatRelative(iso: string, now = new Date()): string {
	const date = new Date(iso);
	if (Number.isNaN(date.getTime())) return '';
	const seconds = Math.round((date.getTime() - now.getTime()) / 1000);
	const abs = Math.abs(seconds);
	if (abs < 60) return relativeFormatter.format(seconds, 'second');
	if (abs < 3600) return relativeFormatter.format(Math.round(seconds / 60), 'minute');
	if (abs < 86400) return relativeFormatter.format(Math.round(seconds / 3600), 'hour');
	if (abs < 86400 * 30) return relativeFormatter.format(Math.round(seconds / 86400), 'day');
	if (abs < 86400 * 365)
		return relativeFormatter.format(Math.round(seconds / (86400 * 30)), 'month');
	return relativeFormatter.format(Math.round(seconds / (86400 * 365)), 'year');
}

const timeFormatter = new Intl.DateTimeFormat(undefined, {
	hour: '2-digit',
	minute: '2-digit'
});

export function formatTime(iso: string): string {
	const date = new Date(iso);
	if (Number.isNaN(date.getTime())) return '';
	return timeFormatter.format(date);
}

export function toDateTimeLocal(iso?: string | null): string {
	if (!iso) return '';
	const date = new Date(iso);
	if (Number.isNaN(date.getTime())) return '';
	const pad = (value: number) => String(value).padStart(2, '0');
	return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}T${pad(date.getHours())}:${pad(date.getMinutes())}`;
}

export function fromDateTimeLocal(value: string): string | undefined {
	if (!value) return undefined;
	const date = new Date(value);
	if (Number.isNaN(date.getTime())) return undefined;
	return date.toISOString();
}
