import { userEvent } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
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

	it('shows Remove from board only when removal is allowed', async () => {
		const onRemove = vi.fn();
		const screen = await render(AvatarProfile, {
			props: {
				name: 'Bob Member',
				email: 'bob@example.com',
				canRemove: true,
				onRemove
			}
		});
		const trigger = screen.container.querySelector<HTMLButtonElement>('button.avatar-trigger')!;
		trigger.click();
		await expect.poll(() => screen.container.querySelector('.profile-panel')).not.toBeNull();
		const remove = screen.container.querySelector<HTMLButtonElement>('.remove-action')!;
		expect(remove.textContent).toBe('Remove from board');
		remove.click();
		await expect.poll(() => onRemove.mock.calls.length).toBe(1);
		await expect.poll(() => screen.container.querySelector('.profile-panel')).toBeNull();
	});
});
