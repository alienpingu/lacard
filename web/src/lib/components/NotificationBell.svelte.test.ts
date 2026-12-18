import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';

import NotificationBell from './NotificationBell.svelte';

function panel(): HTMLElement | null {
	return document.body.querySelector<HTMLElement>('.panel');
}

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

	it('renders a fixed top-layer panel beside the trigger and closes on outside click/Escape', async () => {
		const screen = await render(NotificationBell);
		const trigger = screen.container.querySelector<HTMLButtonElement>('button.bell')!;
		trigger.getBoundingClientRect = () => ({
			top: 10,
			bottom: 46,
			left: 300,
			right: 336,
			width: 36,
			height: 36,
			x: 300,
			y: 10,
			toJSON: () => ({})
		});

		trigger.click();
		await expect.poll(() => panel()).not.toBeNull();
		const popover = panel()!;
		expect(screen.container.querySelector('.panel')).toBeNull();
		expect(getComputedStyle(popover).position).toBe('fixed');
		expect(getComputedStyle(popover).zIndex).toBe('1000');
		await expect.poll(() => popover.style.left).not.toBe('');
		expect(parseInt(popover.style.top, 10)).toBeGreaterThanOrEqual(54);
		await expect
			.poll(() => document.activeElement)
			.toBe(popover.querySelector('button[aria-label="Close"]'));

		popover.click();
		expect(panel()).not.toBeNull();

		const outside = document.createElement('button');
		document.body.append(outside);
		try {
			outside.dispatchEvent(new PointerEvent('pointerdown', { bubbles: true }));
			await expect.poll(() => panel()).toBeNull();
		} finally {
			outside.remove();
		}

		trigger.click();
		await expect.poll(() => panel()).not.toBeNull();
		window.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }));
		await expect.poll(() => panel()).toBeNull();
		await expect.poll(() => document.activeElement === trigger).toBe(true);
	});
});
