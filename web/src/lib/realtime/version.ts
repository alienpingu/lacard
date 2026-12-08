/**
 * Realtime events are version hints, not state. A client that sees the next
 * version refetches after a short debounce; a gap means events were lost, so it
 * refetches immediately. Anything at or below the local version is stale.
 */
export type SyncAction = 'ignore' | 'sync' | 'sync-now';

export function nextSyncAction(localVersion: number, eventVersion: number): SyncAction {
	if (!Number.isFinite(eventVersion) || eventVersion <= localVersion) return 'ignore';
	return eventVersion > localVersion + 1 ? 'sync-now' : 'sync';
}
