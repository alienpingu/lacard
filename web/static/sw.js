/* LaCard service worker: web push delivery and notification clicks. */

self.addEventListener('install', () => {
	self.skipWaiting();
});

self.addEventListener('activate', (event) => {
	event.waitUntil(self.clients.claim());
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
			data: { url: data.url || '/' },
			icon: '/icon-192.png',
			badge: '/icon.png'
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
