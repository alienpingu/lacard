import type { ColumnView, Member } from '$lib/api/types';

import { dueState, dueWithinWeek } from './date';
import { flattenCards } from './tree';

export type StatBucket = {
	key: string;
	label: string;
	total: number;
	done: number;
	estimate: number;
	overdue: number;
};

export type BoardStats = {
	total: number;
	done: number;
	open: number;
	completion: number;
	overdue: number;
	today: number;
	week: number;
	noDue: number;
	blocked: number;
	unassigned: number;
	comments: number;
	estimateTotal: number;
	estimateDone: number;
	estimateRemaining: number;
	averageEstimate: number;
	byColumn: StatBucket[];
	byAssignee: StatBucket[];
	byTag: StatBucket[];
};

function bucket(map: Map<string, StatBucket>, key: string, label: string): StatBucket {
	let item = map.get(key);
	if (!item) {
		item = { key, label, total: 0, done: 0, estimate: 0, overdue: 0 };
		map.set(key, item);
	}
	return item;
}

export function boardStats(
	columns: ColumnView[],
	members: Member[] = [],
	now = new Date()
): BoardStats {
	const cards = flattenCards(columns);
	const memberNames = new Map(members.map((member) => [member.user_id, member.display_name]));
	const byColumn = new Map<string, StatBucket>();
	const byAssignee = new Map<string, StatBucket>();
	const byTag = new Map<string, StatBucket>();

	const stats: BoardStats = {
		total: cards.length,
		done: 0,
		open: 0,
		completion: 0,
		overdue: 0,
		today: 0,
		week: 0,
		noDue: 0,
		blocked: 0,
		unassigned: 0,
		comments: 0,
		estimateTotal: 0,
		estimateDone: 0,
		estimateRemaining: 0,
		averageEstimate: 0,
		byColumn: [],
		byAssignee: [],
		byTag: []
	};

	let estimatedCards = 0;

	for (const { card, columnTitle } of cards) {
		const estimate = card.estimate ?? 0;
		const column = bucket(byColumn, columnTitle, columnTitle);
		column.total += 1;
		column.estimate += estimate;

		if (card.done) {
			stats.done += 1;
			column.done += 1;
		} else {
			stats.open += 1;
		}

		if (estimate > 0) {
			estimatedCards += 1;
			stats.estimateTotal += estimate;
			if (card.done) {
				stats.estimateDone += estimate;
			} else {
				stats.estimateRemaining += estimate;
			}
		}

		const state = dueState(card, now);
		if (state === 'overdue') {
			stats.overdue += 1;
			column.overdue += 1;
		} else if (state === 'today') {
			stats.today += 1;
		}
		if (card.due_at && !card.done && dueWithinWeek(card.due_at, now)) {
			stats.week += 1;
		}
		if (!card.due_at) {
			stats.noDue += 1;
		}

		if (card.blocked) stats.blocked += 1;
		const cardAssignees = card.assignee_ids?.length
			? card.assignee_ids
			: card.assignee_id
				? [card.assignee_id]
				: [];
		if (cardAssignees.length === 0) stats.unassigned += 1;
		stats.comments += card.comment_count ?? 0;

		const assigneeIds = cardAssignees.length > 0 ? cardAssignees : [null];
		for (const assigneeId of assigneeIds) {
			const assigneeKey = assigneeId ?? 'unassigned';
			const assigneeLabel = assigneeId
				? (memberNames.get(assigneeId) ?? 'Unknown member')
				: 'Unassigned';
			const assignee = bucket(byAssignee, assigneeKey, assigneeLabel);
			assignee.total += 1;
			assignee.estimate += estimate;
			if (card.done) assignee.done += 1;
			if (state === 'overdue') assignee.overdue += 1;
		}

		for (const tag of card.tags ?? []) {
			const tagBucket = bucket(byTag, tag.id, tag.name);
			tagBucket.total += 1;
			tagBucket.estimate += estimate;
			if (card.done) tagBucket.done += 1;
			if (state === 'overdue') tagBucket.overdue += 1;
		}
	}

	stats.completion = stats.total === 0 ? 0 : (stats.done / stats.total) * 100;
	stats.averageEstimate = estimatedCards === 0 ? 0 : stats.estimateTotal / estimatedCards;
	stats.byColumn = [...byColumn.values()].sort((a, b) => a.label.localeCompare(b.label));
	stats.byAssignee = [...byAssignee.values()].sort((a, b) => b.total - a.total);
	stats.byTag = [...byTag.values()].sort((a, b) => b.total - a.total);

	return stats;
}

/**
 * Sums point estimates per column in column order, including columns with no
 * cards or zero estimates. Sub-cards inherit their parent column.
 */
export function columnPointTotals(columns: ColumnView[]): { label: string; value: number }[] {
	return columns.map((column) => {
		const cards = flattenCards([column]);
		const value = cards.reduce((sum, { card }) => sum + (card.estimate ?? 0), 0);
		return { label: column.title, value };
	});
}

export type ChartSeries = { label: string; value: number };

/**
 * Keeps the top `limit` series by value and aggregates the rest into "Other".
 * The total is preserved so dense charts stay readable without losing data.
 */
export function limitChartSeries(series: ChartSeries[], limit = 8): ChartSeries[] {
	if (series.length <= limit) return series;
	const ranked = [...series].sort((a, b) => b.value - a.value || a.label.localeCompare(b.label));
	const top = ranked.slice(0, limit);
	const rest = ranked.slice(limit);
	const otherValue = rest.reduce((sum, item) => sum + item.value, 0);
	return [...top, { label: 'Other', value: otherValue }];
}

export type BoardPointBucket = {
	key: string;
	label: string;
	total: number;
	completed: number;
	remaining: number;
};

/**
 * Aggregates point estimates per column in column order, including columns
 * with no cards or zero estimates.
 */
export function columnPointStats(columns: ColumnView[]): BoardPointBucket[] {
	return columns.map((column) => {
		let total = 0;
		let completed = 0;
		for (const { card } of flattenCards([column])) {
			const estimate = card.estimate ?? 0;
			total += estimate;
			if (card.done) completed += estimate;
		}
		return {
			key: column.id,
			label: column.title,
			total,
			completed,
			remaining: Math.max(0, total - completed)
		};
	});
}

/**
 * Aggregates point estimates per board. Space views prefix column titles with
 * the board name ("Board · Column"); board views use the fallback board name.
 */
export function boardPointStats(
	columns: ColumnView[],
	fallbackLabel = 'Board'
): BoardPointBucket[] {
	const buckets = new Map<string, BoardPointBucket>();
	for (const column of columns) {
		const separator = column.title.indexOf(' · ');
		const label = separator >= 0 ? column.title.slice(0, separator) : fallbackLabel;
		let bucket = buckets.get(label);
		if (!bucket) {
			bucket = { key: label, label, total: 0, completed: 0, remaining: 0 };
			buckets.set(label, bucket);
		}
		for (const { card } of flattenCards([column])) {
			const estimate = card.estimate ?? 0;
			bucket.total += estimate;
			if (card.done) bucket.completed += estimate;
		}
	}
	return [...buckets.values()].map((bucket) => ({
		...bucket,
		remaining: Math.max(0, bucket.total - bucket.completed)
	}));
}
