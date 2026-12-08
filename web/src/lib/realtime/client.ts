import { Centrifuge } from 'centrifuge';

let client: Centrifuge | null = null;
let started = false;

async function fetchToken(path: string, body?: unknown): Promise<string> {
	const response = await fetch(path, {
		method: 'POST',
		credentials: 'include',
		headers: body ? { 'Content-Type': 'application/json' } : undefined,
		body: body ? JSON.stringify(body) : undefined
	});
	if (!response.ok) {
		throw new Error(`Realtime token request failed (${response.status})`);
	}
	const data = (await response.json()) as { token: string };
	return data.token;
}

export function getCentrifuge(): Centrifuge {
	if (client) return client;

	const protocol = location.protocol === 'https:' ? 'wss:' : 'ws:';
	client = new Centrifuge(`${protocol}//${location.host}/connection/websocket`, {
		getToken: () => fetchToken('/api/v1/realtime/connection-token')
	});
	return client;
}

export function startRealtime(): void {
	if (started) return;
	started = true;
	getCentrifuge().connect();
}

export function stopRealtime(): void {
	if (client) {
		client.disconnect();
	}
	client = null;
	started = false;
}

export function subscriptionToken(channel: string): Promise<string> {
	return fetchToken('/api/v1/realtime/subscription-token', { channel });
}
