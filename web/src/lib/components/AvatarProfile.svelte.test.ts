import { userEvent } from 'vitest/browser';
import { describe, expect, it } from 'vitest';
import { render } from 'vitest-browser-svelte';

import AvatarProfile from './AvatarProfile.svelte';

describe('AvatarProfile', () => {
	it('opens a profile overlay with name and email, closes on outside click and Escape', async () => {
		const screen = await render(AvatarProfile, {
			props: { name: 'Alice Example', email: 'alice@example.com' }
		});

		const trigger = screen.container.querySelector<HTMLButtonElement>('button.avatar-trigger')!;
		expect(trigger.getAttribute('aria-expanded')).toBe('false');
		expect(screen.container.querySelector('.profile-panel')).toBeNull();

		await userEvent.click(trigger);
		await expect.poll(() => screen.container.querySelector('.profile-panel')).not.toBeNull();
		expect(trigger.getAttribute('aria-expanded')).toBe('true');
		const panel = screen.container.querySelector('.profile-panel')!;
		expect(panel.textContent).toContain('Alice Example');
		expect(panel.textContent).toContain('alice@example.com');
		expect(panel.textContent).not.toMatch(/message|dm/i);

		const outside = document.createElement('button');
		document.body.append(outside);
		try {
			outside.click();
			await expect.poll(() => screen.container.querySelector('.profile-panel')).toBeNull();
		} finally {
			outside.remove();
		}

		await userEvent.click(trigger);
		await expect.poll(() => screen.container.querySelector('.profile-panel')).not.toBeNull();
		window.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }));
		await expect.poll(() => screen.container.querySelector('.profile-panel')).toBeNull();
		await expect.poll(() => document.activeElement === trigger).toBe(true);
	});
});
