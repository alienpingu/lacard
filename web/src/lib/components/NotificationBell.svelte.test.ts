import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';

import NotificationBell from './NotificationBell.svelte';

describe('NotificationBell', () => {
	beforeEach(() => {
		vi.stubGlobal(
			'fetch',
			vi.fn(() =>
				Promise.resolve(
					new Response(JSON.stringify({ items: [], unread: 0 }), {
						status: 200,
						headers: { 'Content-Type': 'application/json' }
					})
				)
			)
		);
	});

	afterEach(() => {
		vi.unstubAllGlobals();
	});

	it('closes the panel on outside click and Escape', async () => {
		const screen = await render(NotificationBell);

		const trigger = screen.getByRole('button', { name: 'Notifications' });
		await trigger.click();
		await expect.poll(() => screen.container.querySelector('.panel')).not.toBeNull();

		screen.container.querySelector<HTMLElement>('.panel')!.click();
		expect(screen.container.querySelector('.panel')).not.toBeNull();

		const outside = document.createElement('button');
		document.body.append(outside);
		try {
			outside.click();
			await expect.poll(() => screen.container.querySelector('.panel')).toBeNull();
		} finally {
			outside.remove();
		}

		await trigger.click();
		expect(screen.container.querySelector('.panel')).not.toBeNull();
		window.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }));
		await expect.poll(() => screen.container.querySelector('.panel')).toBeNull();
	});
});
