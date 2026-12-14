import type { Subscription } from 'centrifuge';

import type { UserEvent } from '$lib/api/types';

import { getCentrifuge, releaseSubscription, subscriptionToken } from './client';

type Handler = (event: UserEvent) => void;

const handlers = new Set<Handler>();
let subscription: Subscription | null = null;
let currentUser = '';

/** Subscribe once to the signed-in user's personal channel. */
export function startUserChannel(userId: string): void {
	if (!userId || currentUser === userId) return;
	stopUserChannel();
	currentUser = userId;
	const channel = `user:${userId}`;
	subscription = getCentrifuge().newSubscription(channel, {
		getToken: () => subscriptionToken(channel)
	});
	subscription.on('publication', (ctx) => {
		const event = ctx.data as UserEvent;
		for (const handler of handlers) handler(event);
	});
	subscription.subscribe();
}

export function stopUserChannel(): void {
	releaseSubscription(subscription);
	subscription = null;
	currentUser = '';
}

export function onUserEvent(handler: Handler): () => void {
	handlers.add(handler);
	return () => handlers.delete(handler);
}
