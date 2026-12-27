import type { Card, ColumnView } from '$lib/api/types';

import { dueState, dueWithinWeek } from './date';

export type DueFilter = 'all' | 'overdue' | 'today' | 'week';

export type BoardFilters = {
	query: string;
	assignee: string;
	tag: string;
	due: DueFilter;
};

export const noFilters: BoardFilters = {
	query: '',
	assignee: '',
	tag: '',
	due: 'all'
};

export function hasActiveFilters(filters: BoardFilters): boolean {
	return (
		filters.query.trim() !== '' ||
		filters.assignee !== '' ||
		filters.tag !== '' ||
		filters.due !== 'all'
	);
}

export function cardMatches(card: Card, filters: BoardFilters, now = new Date()): boolean {
	const query = filters.query.trim().toLowerCase();
	if (query) {
		const haystack = `${card.title} ${card.description}`.toLowerCase();
		if (!haystack.includes(query)) return false;
	}

	const assignees = card.assignee_ids?.length
		? card.assignee_ids
		: card.assignee_id
			? [card.assignee_id]
			: [];
	if (filters.assignee && !assignees.includes(filters.assignee)) return false;

	if (filters.tag && !(card.tags ?? []).some((tag) => tag.id === filters.tag)) return false;

	if (filters.due !== 'all') {
		const state = dueState(card, now);
		if (state === 'done' || state === 'none') return false;
		if (filters.due === 'overdue' && state !== 'overdue') return false;
		if (filters.due === 'today' && state !== 'today') return false;
		if (
			filters.due === 'week' &&
			state !== 'overdue' &&
			state !== 'today' &&
			!dueWithinWeek(card.due_at as string, now)
		) {
			return false;
		}
	}

	return true;
}

/**
 * A card is visible if it matches, or if any descendant matches. When a card
 * matches, its children remain visible so the tree keeps its context.
 */
export function filterCard(card: Card, filters: BoardFilters, now = new Date()): Card | null {
	const selfMatches = cardMatches(card, filters, now);
	const children = (card.children ?? [])
		.map((child) => filterCard(child, filters, now))
		.filter((child): child is Card => child !== null);

	if (!selfMatches && children.length === 0) return null;

	return {
		...card,
		children: selfMatches ? (card.children ?? []) : children
	};
}

export function filterColumns(
	columns: ColumnView[],
	filters: BoardFilters,
	now = new Date()
): ColumnView[] {
	return columns.map((column) => ({
		...column,
		cards: (column.cards ?? [])
			.map((card) => filterCard(card, filters, now))
			.filter((card): card is Card => card !== null)
	}));
}

export function countCards(columns: ColumnView[]): number {
	let total = 0;
	for (const column of columns) {
		for (const card of column.cards ?? []) {
			total += 1 + countChildren(card);
		}
	}
	return total;
}

function countChildren(card: Card): number {
	return (card.children ?? []).reduce((sum, child) => sum + 1 + countChildren(child), 0);
}

/**
 * The card's own estimate plus every descendant estimate. The API supplies
 * these totals, but the client fallback keeps filters and older snapshots
 * consistent.
 */
export function estimateTotal(card: Card): number {
	const own = card.estimate ?? 0;
	return own + descendantEstimate(card);
}

/** Size contributed only by descendants. */
export function descendantEstimate(card: Card): number {
	if (card.descendant_estimate != null && card.descendant_estimate > 0) {
		return card.descendant_estimate;
	}
	return (card.children ?? []).reduce(
		(sum, child) => sum + (child.estimate ?? 0) + descendantEstimate(child),
		0
	);
}

/** Total number of cards below this card. */
export function descendantCount(card: Card): number {
	if (card.descendant_count != null && card.descendant_count > 0) {
		return card.descendant_count;
	}
	return (card.children ?? []).reduce((sum, child) => sum + 1 + descendantCount(child), 0);
}

export function findCardInColumns(columns: ColumnView[], cardId: string): Card | null {
	for (const column of columns) {
		const found = findCard(cardIn(column.cards), cardId);
		if (found) return found;
	}
	return null;
}

export type FlatCard = {
	card: Card;
	depth: number;
	columnTitle: string;
};

/** Flatten the board tree into a depth-ordered list for card pickers. */
export function flattenCards(columns: ColumnView[]): FlatCard[] {
	const flat: FlatCard[] = [];
	const walk = (cards: Card[], depth: number, columnTitle: string): void => {
		for (const card of cards) {
			flat.push({ card, depth, columnTitle });
			walk(card.children ?? [], depth + 1, columnTitle);
		}
	};
	for (const column of columns) {
		walk(column.cards ?? [], 0, column.title);
	}
	return flat;
}

/**
 * Cards that may be selected as the blocker for currentId. Self-references and
 * cards whose existing blocking chain already leads back to currentId are
 * excluded, so the picker cannot create an obvious cycle.
 */
export function blockingCandidates(columns: ColumnView[], currentId: string): FlatCard[] {
	const flat = flattenCards(columns);
	const byId = new Map(flat.map((item) => [item.card.id, item.card]));
	const chainReaches = (startId: string, targetId: string): boolean => {
		const seen = new Set<string>();
		let next = byId.get(startId)?.blocked_by_card_id ?? undefined;
		while (next) {
			if (next === targetId) return true;
			if (seen.has(next)) return false;
			seen.add(next);
			next = byId.get(next)?.blocked_by_card_id ?? undefined;
		}
		return false;
	};
	return flat.filter(
		(item) => item.card.id !== currentId && !chainReaches(item.card.id, currentId)
	);
}

function cardIn(cards: Card[] | null | undefined): Card[] {
	return cards ?? [];
}

function findCard(cards: Card[], cardId: string): Card | null {
	for (const card of cards) {
		if (card.id === cardId) return card;
		const child = findCard(card.children ?? [], cardId);
		if (child) return child;
	}
	return null;
}
