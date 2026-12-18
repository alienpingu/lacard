import type { Board, ColumnView, Member, Snapshot } from '$lib/api/types';

/**
 * Combine every loaded board snapshot into one column list for space-level
 * aggregate views. Column titles are prefixed with the board name so rows and
 * calendar items remain identifiable across boards.
 */
export function mergeSpaceColumns(
	boards: Board[],
	snapshots: Record<string, Snapshot | undefined>
): ColumnView[] {
	return boards.flatMap((board) => {
		const snapshot = snapshots[board.id];
		if (!snapshot) return [];
		return (snapshot.columns ?? []).map((column) => ({
			...column,
			title: `${board.name} · ${column.title}`
		}));
	});
}

/** Unique members across every loaded board snapshot, keyed by user id. */
export function mergeSpaceMembers(snapshots: Record<string, Snapshot | undefined>): Member[] {
	const members = new Map<string, Member>();
	for (const snapshot of Object.values(snapshots)) {
		for (const member of snapshot?.members ?? []) {
			if (!members.has(member.user_id)) members.set(member.user_id, member);
		}
	}
	return [...members.values()];
}
