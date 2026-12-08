import type { Card } from '$lib/api/types';

export type CardMoveTarget = {
	before_id?: string;
	after_id?: string;
};

/**
 * Translates the cards after a drop into the API's position anchors. The moved
 * card is already part of the destination list here; before_id wins when both
 * neighbours exist.
 */
export function moveTargetFor(items: Card[], movedId: string): CardMoveTarget | null {
	const index = items.findIndex((card) => card.id === movedId);
	if (index < 0) return null;

	const before = items[index + 1];
	const after = items[index - 1];

	return before ? { before_id: before.id } : after ? { after_id: after.id } : {};
}

/** True when two card lists contain the same ids in the same order. */
export function sameCardOrder(items: Card[], cards: Card[] | null | undefined): boolean {
	const expected = cards ?? [];
	if (items.length !== expected.length) return false;

	return items.every((card, index) => card.id === expected[index].id);
}
