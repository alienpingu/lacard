import type { Subscription } from 'centrifuge';

import type { BoardEvent, OnlineUser } from '$lib/api/types';
import type { BoardStore } from '$lib/stores/board.svelte';

import { getCentrifuge, releaseSubscription, subscriptionToken } from './client';

type ConnectionInfo = {
	display_name?: string;
	email?: string;
};

/**
 * Manages one board subscription. The snapshot remains the source of truth:
 * events are version hints that trigger a coalesced resync.
 */
export class BoardRealtime {
	private store: BoardStore;
	private subscription: Subscription;
	private firstSubscribe = true;

	constructor(boardId: string, store: BoardStore) {
		this.store = store;
		const channel = `board:${boardId}`;
		const client = getCentrifuge();
		// A previous visit only unsubscribed; the SDK keeps the channel in its
		// registry, and newSubscription() throws on duplicates. Clear any stale
		// entry so revisiting a board never surfaces a 500 error page.
		client.removeSubscription(client.getSubscription(channel));

		this.subscription = client.newSubscription(channel, {
			getToken: () => subscriptionToken(channel),
			joinLeave: true
		});

		this.subscription.on('publication', (ctx) => {
			this.store.applyEvent(ctx.data as BoardEvent);
		});

		this.subscription.on('subscribed', () => {
			void this.refreshPresence();
			if (this.firstSubscribe) {
				this.firstSubscribe = false;
			} else {
				// Reconnected after a network drop or server restart: resync.
				this.store.scheduleSync(true);
			}
		});

		this.subscription.on('join', () => {
			void this.refreshPresence();
		});
		this.subscription.on('leave', () => {
			void this.refreshPresence();
		});
		this.subscription.on('error', (ctx) => {
			console.warn('board subscription error', ctx);
		});
	}

	start(): void {
		this.subscription.subscribe();
	}

	destroy(): void {
		releaseSubscription(this.subscription);
		this.store.setPresence([]);
	}

	private async refreshPresence(): Promise<void> {
		try {
			const result = await this.subscription.presence();
			const users = new Map<string, OnlineUser>();
			for (const client of Object.values(result.clients ?? {})) {
				if (!client.user) continue;
				const info = client.connInfo as ConnectionInfo | undefined;
				users.set(client.user, {
					id: client.user,
					name: info?.display_name || 'Someone'
				});
			}
			this.store.setPresence([...users.values()]);
		} catch {
			this.store.setPresence([]);
		}
	}
}
