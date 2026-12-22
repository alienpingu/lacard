/* LaCard service worker: offline app shell, web push delivery and notification clicks. */

const CACHE_VERSION = 'lacard-shell-v2';
const APP_SHELL = [
	'/',
	'/index.html',
	'/manifest.webmanifest',
	'/offline.html',
	'/icon.png',
	'/icon-192.png',
	'/icon-512.png'
];

self.addEventListener('install', (event) => {
	event.waitUntil(
		caches
			.open(CACHE_VERSION)
			.then((cache) => cache.addAll(APP_SHELL))
			.catch(() => {})
			.then(() => self.skipWaiting())
	);
});

self.addEventListener('activate', (event) => {
	event.waitUntil(
		caches
			.keys()
			.then((keys) =>
				Promise.all(keys.filter((key) => key !== CACHE_VERSION).map((key) => caches.delete(key)))
			)
			.then(() => self.clients.claim())
	);
});

self.addEventListener('message', (event) => {
	if (event.data === 'SKIP_WAITING') self.skipWaiting();
});

self.addEventListener('fetch', (event) => {
	const request = event.request;
	if (request.method !== 'GET') return;
	const url = new URL(request.url);
	if (url.origin !== self.location.origin) return;
	if (url.pathname.startsWith('/api/') || url.pathname.startsWith('/connection/')) return;

	if (request.mode === 'navigate') {
		event.respondWith(
			fetch(request)
				.then((response) => {
					if (response.ok) {
						const copy = response.clone();
						void caches.open(CACHE_VERSION).then((cache) => cache.put('/', copy));
					}
					return response;
				})
				.catch(async () => {
					const cache = await caches.open(CACHE_VERSION);
					return (
						(await cache.match(request)) ||
						(await cache.match('/')) ||
						(await cache.match('/offline.html')) ||
						new Response('LaCard is offline.', {
							status: 503,
							headers: { 'Content-Type': 'text/plain; charset=utf-8' }
						})
					);
				})
		);
		return;
	}

	if (url.pathname.startsWith('/_app/immutable/')) {
		event.respondWith(
			caches.open(CACHE_VERSION).then(async (cache) => {
				const cached = await cache.match(request);
				if (cached) return cached;
				const response = await fetch(request);
				if (response.ok) void cache.put(request, response.clone());
				return response;
			})
		);
		return;
	}

	event.respondWith(
		fetch(request)
			.then((response) => {
				if (response.ok) {
					const copy = response.clone();
					void caches.open(CACHE_VERSION).then((cache) => cache.put(request, copy));
				}
				return response;
			})
			.catch(async () => {
				const cache = await caches.open(CACHE_VERSION);
				return (await cache.match(request)) || Response.error();
			})
	);
});

self.addEventListener('push', (event) => {
	let data = {};
	try {
		data = event.data ? event.data.json() : {};
	} catch {
		data = { title: 'LaCard', body: event.data ? event.data.text() : '' };
	}

	event.waitUntil(
		self.registration.showNotification(data.title || 'LaCard', {
			body: data.body || '',
			tag: data.tag,
			renotify: Boolean(data.tag),
			data: { url: data.url || '/', kind: data.kind || '' },
			icon: '/icon-192.png',
			badge: '/icon.png',
			vibrate: [120, 60, 120]
		})
	);
});

self.addEventListener('notificationclick', (event) => {
	event.notification.close();
	const target = new URL(event.notification.data?.url || '/', self.location.origin).href;

	event.waitUntil(
		(async () => {
			const windows = await self.clients.matchAll({ type: 'window', includeUncontrolled: true });
			for (const client of windows) {
				if (!client.url.startsWith(self.location.origin)) continue;
				await client.focus();
				if ('navigate' in client) await client.navigate(target);
				return;
			}
			await self.clients.openWindow(target);
		})()
	);
});

self.addEventListener('pushsubscriptionchange', (event) => {
	const oldSubscription = event.oldSubscription;
	const applicationServerKey = oldSubscription?.options?.applicationServerKey;
	event.waitUntil(
		(async () => {
			if (!applicationServerKey) return;
			const subscription = await self.registration.pushManager.subscribe({
				userVisibleOnly: true,
				applicationServerKey
			});
			const payload = subscription.toJSON();
			await fetch('/api/v1/push/subscriptions', {
				method: 'POST',
				credentials: 'include',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify({
					endpoint: payload.endpoint,
					keys: payload.keys,
					user_agent: self.navigator.userAgent
				})
			});
		})().catch(() => {})
	);
});
