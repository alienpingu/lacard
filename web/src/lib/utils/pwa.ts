export const SERVICE_WORKER_URL = '/sw.js';
export const SERVICE_WORKER_VERSION = 'lacard-shell-v2';
export const SERVICE_WORKER_REGISTER_URL = `${SERVICE_WORKER_URL}?v=${SERVICE_WORKER_VERSION}`;

export type PushStatus = 'enabled' | 'denied' | 'unconfigured' | 'unsupported';

export type PushKeyResponse = {
	enabled?: boolean;
	public_key?: string;
};

export function isIosDevice(userAgent: string): boolean {
	return (
		/iPad|iPhone|iPod/.test(userAgent) || (userAgent.includes('Mac') && 'ontouchend' in globalThis)
	);
}

export function isStandalone(): boolean {
	if (typeof window === 'undefined') return false;
	const navigatorWithStandalone = window.navigator as Navigator & { standalone?: boolean };
	return (
		window.matchMedia?.('(display-mode: standalone)').matches === true ||
		navigatorWithStandalone.standalone === true
	);
}

export function pushSupported(): boolean {
	return (
		typeof window !== 'undefined' &&
		'serviceWorker' in navigator &&
		'PushManager' in window &&
		'Notification' in window
	);
}

export function urlBase64ToUint8Array(base64: string): Uint8Array<ArrayBuffer> {
	const padding = '='.repeat((4 - (base64.length % 4)) % 4);
	const normalized = (base64 + padding).replace(/-/g, '+').replace(/_/g, '/');
	const raw = atob(normalized);
	const bytes = new Uint8Array(new ArrayBuffer(raw.length));
	for (let index = 0; index < raw.length; index += 1) {
		bytes[index] = raw.charCodeAt(index);
	}
	return bytes;
}

export function pushGuidance(options: {
	ios: boolean;
	standalone: boolean;
	supported: boolean;
	configured: boolean;
}): string {
	if (options.configured && options.supported) {
		return 'Get native notifications from this app, including the installed web app.';
	}
	if (options.ios && !options.standalone) {
		return 'On iPhone and iPad, notifications require installing LaCard first: tap Share, then Add to Home Screen, and enable them from the installed app.';
	}
	if (options.ios && !options.supported) {
		return 'Update to iOS 16.4 or later in the installed app to enable notifications.';
	}
	if (!options.supported) {
		return 'This browser does not support push notifications.';
	}
	return 'Push notifications are not configured on this server.';
}

async function pushPublicKey(): Promise<string> {
	const response = await fetch('/api/v1/push/public-key', { credentials: 'include' });
	if (!response.ok) return '';
	const data = (await response.json()) as PushKeyResponse;
	return data.enabled && data.public_key ? data.public_key : '';
}

export async function registerServiceWorker(): Promise<ServiceWorkerRegistration | null> {
	if (typeof navigator === 'undefined' || !('serviceWorker' in navigator)) return null;
	try {
		const registration = await navigator.serviceWorker.register(SERVICE_WORKER_REGISTER_URL, {
			scope: '/',
			updateViaCache: 'none'
		});
		void registration.update().catch(() => {});
		return registration;
	} catch {
		return null;
	}
}

function subscriptionPayload(
	subscription: PushSubscription
): ReturnType<PushSubscription['toJSON']> {
	return subscription.toJSON();
}

async function postSubscription(subscription: PushSubscription): Promise<boolean> {
	const payload = subscriptionPayload(subscription);
	const response = await fetch('/api/v1/push/subscriptions', {
		method: 'POST',
		credentials: 'include',
		headers: { 'Content-Type': 'application/json' },
		body: JSON.stringify({
			endpoint: payload.endpoint,
			keys: payload.keys,
			user_agent: navigator.userAgent
		})
	});
	return response.ok;
}

/**
 * Re-registers an existing browser subscription with the server. Called after
 * login and startup so a device stays subscribed after a server-side cleanup or
 * if the subscription was created on another session.
 */
export async function syncPushSubscription(): Promise<boolean> {
	if (!pushSupported() || Notification.permission !== 'granted') return false;
	const key = await pushPublicKey().catch(() => '');
	if (!key) return false;
	const registration = await navigator.serviceWorker.ready;
	const subscription = await registration.pushManager.getSubscription();
	if (!subscription) return false;
	return postSubscription(subscription).catch(() => false);
}

export async function enablePush(): Promise<{ status: PushStatus; message?: string }> {
	if (!pushSupported()) return { status: 'unsupported' };
	const permission = await Notification.requestPermission();
	if (permission !== 'granted') return { status: 'denied' };
	const key = await pushPublicKey().catch(() => '');
	if (!key) return { status: 'unconfigured' };
	const registration = await navigator.serviceWorker.ready;
	const subscription =
		(await registration.pushManager.getSubscription()) ??
		(await registration.pushManager.subscribe({
			userVisibleOnly: true,
			applicationServerKey: urlBase64ToUint8Array(key)
		}));
	const registered = await postSubscription(subscription);
	if (!registered) throw new Error('Could not register this device');
	return { status: 'enabled' };
}

export async function disablePush(): Promise<void> {
	if (!pushSupported()) return;
	const registration = await navigator.serviceWorker.ready;
	const subscription = await registration.pushManager.getSubscription();
	if (!subscription) return;
	await fetch('/api/v1/push/subscriptions', {
		method: 'DELETE',
		credentials: 'include',
		headers: { 'Content-Type': 'application/json' },
		body: JSON.stringify({ endpoint: subscription.endpoint })
	});
	await subscription.unsubscribe();
}
