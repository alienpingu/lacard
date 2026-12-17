import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { createRawSnippet } from 'svelte';

import { boards } from '$lib/stores/boards.svelte';

import AppShell from './AppShell.svelte';

vi.mock('$app/navigation', () => ({ goto: vi.fn(async () => {}) }));
vi.mock('$app/state', () => ({
	page: { params: {}, url: new URL('http://localhost/boards') }
}));

function json(body: unknown, status = 200): Response {
	return new Response(JSON.stringify(body), {
		status,
		headers: { 'Content-Type': 'application/json' }
	});
}

describe('AppShell', () => {
	beforeEach(async () => {
		boards.clear();
		vi.stubGlobal(
			'fetch',
			vi.fn((input: RequestInfo | URL) => {
				const url =
					typeof input === 'string' ? input : input instanceof URL ? input.toString() : input.url;
				if (url.endsWith('/v1/boards')) {
					return Promise.resolve(
						json({
							items: [
								{
									id: 'board-1',
									name: 'Roadmap',
									role: 'owner',
									version: 1,
									space_id: 'space-1',
									space_position: 1024,
									created_at: '',
									updated_at: ''
								},
								{
									id: 'board-2',
									name: 'Personal',
									role: 'owner',
									version: 1,
									created_at: '',
									updated_at: ''
								}
							]
						})
					);
				}
				if (url.endsWith('/v1/spaces')) {
					return Promise.resolve(
						json({ items: [{ id: 'space-1', name: 'Studio', role: 'owner' }] })
					);
				}
				if (url.includes('/v1/notifications')) {
					return Promise.resolve(json({ items: [], unread: 0 }));
				}
				return Promise.resolve(json({ status: 404 }, 404));
			})
		);
		await boards.load(true);
	});

	afterEach(() => {
		vi.unstubAllGlobals();
		boards.clear();
	});

	it('renders spaces as OpenBridge accordions with board actions in a menu', async () => {
		const children = createRawSnippet(() => ({ render: () => '<p>Content</p>' }));
		const screen = await render(AppShell, { props: { children } });

		const accordion = screen.container.querySelector('obc-accordion-item') as HTMLElement & {
			title: string;
		};
		expect(accordion).not.toBeNull();
		expect(accordion.title).toBe('Studio · 1');
		expect(accordion.shadowRoot?.textContent).toContain('Studio');

		const roadmapRow = Array.from(screen.container.querySelectorAll('.board-row')).find((row) =>
			row.textContent?.includes('Roadmap')
		)!;
		const rowButtons = roadmapRow.querySelectorAll('button');
		expect(rowButtons.length).toBe(1);
		expect(rowButtons[0].getAttribute('aria-label')).toBe('Board actions for Roadmap');
		expect(rowButtons[0].textContent?.trim()).toBe('');

		const trigger = roadmapRow.querySelector<HTMLButtonElement>('button.menu-trigger')!;
		trigger.click();
		const menu = roadmapRow.querySelector('obc-context-menu-input') as HTMLElement & {
			open: boolean;
			options: { label: string }[];
		};
		await expect.poll(() => trigger.getAttribute('aria-expanded')).toBe('true');
		await expect.poll(() => menu.open).toBe(true);
		await expect.poll(() => menu.matches(':popover-open')).toBe(true);
		expect(getComputedStyle(menu).position).toBe('fixed');
		expect(menu.options.map((option) => option.label)).toEqual(['Copy board', 'Rename', 'Delete']);

		menu.dispatchEvent(
			new CustomEvent('item-click', {
				detail: { value: 'copy', option: { value: 'copy', label: 'Copy board' } }
			})
		);
		await expect.poll(() => screen.container.querySelector('.dialog')).not.toBeNull();
		expect(screen.container.querySelector('.dialog')?.textContent).toContain('No space');
	});

	it('closes the user menu on outside click and Escape', async () => {
		const children = createRawSnippet(() => ({ render: () => '<p>Content</p>' }));
		const screen = await render(AppShell, { props: { children } });

		const details = screen.container.querySelector<HTMLDetailsElement>('.user-menu')!;
		const summary = details.querySelector('summary')!;
		summary.click();
		await expect.poll(() => details.open).toBe(true);

		const outside = document.createElement('button');
		document.body.append(outside);
		try {
			outside.click();
			await expect.poll(() => details.open).toBe(false);
		} finally {
			outside.remove();
		}

		summary.click();
		await expect.poll(() => details.open).toBe(true);
		window.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }));
		await expect.poll(() => details.open).toBe(false);
	});
});
