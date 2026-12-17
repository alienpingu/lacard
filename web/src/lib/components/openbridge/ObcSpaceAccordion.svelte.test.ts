import { describe, expect, it } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { createRawSnippet } from 'svelte';

import ObcSpaceAccordion from './ObcSpaceAccordion.svelte';

describe('ObcSpaceAccordion', () => {
	it('renders an OpenBridge accordion and toggles its content', async () => {
		const content = createRawSnippet(() => ({
			render: () => '<p>Board inside space</p>'
		}));
		const screen = await render(ObcSpaceAccordion, {
			props: { title: 'Studio · 2', children: content }
		});

		const accordion = screen.container.querySelector('obc-accordion-item') as HTMLElement & {
			open: boolean;
		};
		expect(accordion).not.toBeNull();
		expect(accordion.open).toBe(true);
		expect(screen.container.textContent).toContain('Board inside space');

		const button = accordion.shadowRoot?.querySelector<HTMLButtonElement>('button.content-button');
		expect(button).not.toBeNull();
		button!.click();
		await expect.poll(() => accordion.open).toBe(false);
		button!.click();
		await expect.poll(() => accordion.open).toBe(true);
	});
});
