import { describe, expect, it } from 'vitest';
import { render } from 'vitest-browser-svelte';

import Avatar from './Avatar.svelte';

describe('Avatar', () => {
	it('renders initials when no image URL is set', async () => {
		const screen = await render(Avatar, { props: { name: 'Alice Example' } });
		expect(screen.container.textContent?.trim()).toBe('AE');
		expect(screen.container.querySelector('img')).toBeNull();
	});

	it('renders the profile image URL and falls back to initials on error', async () => {
		const screen = await render(Avatar, {
			props: { name: 'Bob Builder' }
		});
		expect(screen.container.querySelector('img')).toBeNull();
		await screen.rerender({ imageUrl: 'https://example.com/bob.png' });
		const image = screen.container.querySelector('img')!;
		expect(image.getAttribute('src')).toBe('https://example.com/bob.png');
		expect(screen.container.textContent?.trim()).toBe('');

		image.dispatchEvent(new Event('error'));
		await expect.poll(() => screen.container.textContent?.trim()).toBe('BB');
		expect(screen.container.querySelector('img')).toBeNull();
	});
});
