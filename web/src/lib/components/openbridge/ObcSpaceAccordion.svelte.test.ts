import { describe, expect, it } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { createRawSnippet } from 'svelte';

import ObcSpaceAccordion from './ObcSpaceAccordion.svelte';

describe('ObcSpaceAccordion', () => {
	it('opens the space from the title and toggles boards from the arrow', async () => {
		const content = createRawSnippet(() => ({
			render: () => '<p>Board inside space</p>'
		}));
		const screen = await render(ObcSpaceAccordion, {
			props: { title: 'Studio', href: '/s/space-1', count: 2, children: content }
		});

		const link = screen.container.querySelector<HTMLAnchorElement>('a.title-link');
		expect(link).not.toBeNull();
		expect(link!.getAttribute('href')).toBe('/s/space-1');
		expect(link!.textContent).toContain('Studio');
		expect(link!.textContent).toContain('2');
		expect(screen.container.textContent).toContain('Board inside space');

		const toggle = screen.container.querySelector<HTMLButtonElement>('button.toggle')!;
		expect(toggle.getAttribute('aria-expanded')).toBe('true');
		expect(toggle.getAttribute('aria-label')).toBe('Collapse Studio boards');
		toggle.click();

		await expect.poll(() => toggle.getAttribute('aria-expanded')).toBe('false');
		expect(toggle.getAttribute('aria-label')).toBe('Expand Studio boards');
		expect(screen.container.textContent).not.toContain('Board inside space');
		toggle.click();
		await expect.poll(() => toggle.getAttribute('aria-expanded')).toBe('true');
		expect(screen.container.textContent).toContain('Board inside space');
	});
});

describe('ObcSpaceAccordion compact mode', () => {
	it('shows only the space initial with full accessible label', async () => {
		const content = createRawSnippet(() => ({
			render: () => '<p>Board inside space</p>'
		}));
		const screen = await render(ObcSpaceAccordion, {
			props: { title: 'Solovera', href: '/s/solovera', count: 4, compact: true, children: content }
		});
		const link = screen.container.querySelector<HTMLAnchorElement>('a.title-link')!;
		expect(link.textContent?.trim()).toBe('S');
		expect(link.getAttribute('aria-label')).toBe('Space Solovera');
		expect(link.getAttribute('title')).toBe('Solovera');
		expect(screen.container.querySelector('button.toggle')).toBeNull();
		expect(link.textContent).not.toContain('4');
	});
});
