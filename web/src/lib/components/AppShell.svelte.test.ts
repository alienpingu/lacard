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

	it('renders spaces as accordions with a space overview title link and arrow toggle', async () => {
		const children = createRawSnippet(() => ({ render: () => '<p>Content</p>' }));
		const screen = await render(AppShell, { props: { children } });

		const accordion = screen.container.querySelector('.space-accordion')!;
		expect(accordion).not.toBeNull();
		const titleLink = accordion.querySelector<HTMLAnchorElement>('a.title-link')!;
		expect(titleLink.textContent).toContain('Studio');
		expect(titleLink.getAttribute('href')).toBe('/s/space-1');
		const toggle = accordion.querySelector<HTMLButtonElement>('button.toggle')!;
		expect(toggle.getAttribute('aria-expanded')).toBe('true');
		toggle.click();
		await expect.poll(() => toggle.getAttribute('aria-expanded')).toBe('false');
		expect(accordion.textContent).not.toContain('Roadmap');
		toggle.click();
		await expect.poll(() => toggle.getAttribute('aria-expanded')).toBe('true');

		const roadmapRow = Array.from(screen.container.querySelectorAll('.board-row')).find((row) =>
			row.textContent?.includes('Roadmap')
		)!;
		const rowButtons = roadmapRow.querySelectorAll('button');
		expect(rowButtons.length).toBe(1);
		expect(rowButtons[0].getAttribute('aria-label')).toBe('Board actions for Roadmap');
		expect(rowButtons[0].textContent?.trim()).toBe('');

		const trigger = roadmapRow.querySelector<HTMLButtonElement>('button.menu-trigger')!;
		trigger.click();
		await expect.poll(() => trigger.getAttribute('aria-expanded')).toBe('true');
		const menu = Array.from(document.querySelectorAll('obc-context-menu-input')).find(
			(node) => (node as HTMLElement).style.display === 'block'
		) as
			| (HTMLElement & {
					open: boolean;
					options: { label: string }[];
			  })
			| undefined;
		expect(menu).toBeDefined();
		await expect.poll(() => menu!.open).toBe(true);
		expect(getComputedStyle(menu!).position).toBe('fixed');
		expect(getComputedStyle(menu!).zIndex).toBe('1000');
		expect(menu!.options.map((option) => option.label)).toEqual(['Copy board', 'Rename', 'Delete']);
		const menuBox = menu!.getBoundingClientRect();
		const triggerBox = trigger.getBoundingClientRect();
		expect(menuBox.top).toBeGreaterThanOrEqual(triggerBox.bottom);
		const topmost = document.elementFromPoint(menuBox.left + menuBox.width / 2, menuBox.top + 8);
		expect(topmost === menu || Boolean(topmost && menu!.contains(topmost))).toBe(true);

		menu!.dispatchEvent(
			new CustomEvent('item-click', {
				detail: { value: 'copy', option: { value: 'copy', label: 'Copy board' } }
			})
		);
		await expect.poll(() => screen.container.querySelector('.dialog')).not.toBeNull();
		expect(screen.container.querySelector('.dialog')?.textContent).toContain('No space');
	});

	it('keeps a single Boards label and renders standalone boards above spaces', async () => {
		const children = createRawSnippet(() => ({ render: () => '<p>Content</p>' }));
		const screen = await render(AppShell, { props: { children } });

		const labels = Array.from(screen.container.querySelectorAll('.sidebar .label')).map((node) =>
			node.textContent?.trim()
		);
		expect(labels.filter((label) => label === 'Boards')).toHaveLength(1);

		const rows = Array.from(screen.container.querySelectorAll('.sidebar .board-row')).map((row) =>
			row.textContent?.trim()
		);
		expect(rows.findIndex((text) => text?.includes('Personal'))).toBeLessThan(
			rows.findIndex((text) => text?.includes('Roadmap'))
		);
		expect(screen.container.querySelector('.boards-head')).toBeNull();
	});

	it('shows standalone boards for users with no spaces and boards whose space is not accessible', async () => {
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
									id: 'board-in-space',
									name: 'Invited Board',
									role: 'member',
									version: 1,
									space_id: 'inaccessible-space',
									space_position: 1024,
									created_at: '',
									updated_at: ''
								}
							]
						})
					);
				}
				if (url.endsWith('/v1/spaces')) {
					return Promise.resolve(json({ items: [] }));
				}
				if (url.includes('/v1/notifications')) {
					return Promise.resolve(json({ items: [], unread: 0 }));
				}
				return Promise.resolve(json({ status: 404 }, 404));
			})
		);
		await boards.load(true);
		const children = createRawSnippet(() => ({ render: () => '<p>Content</p>' }));
		const screen = await render(AppShell, { props: { children } });

		const rows = Array.from(screen.container.querySelectorAll('.sidebar .board-row')).map((row) =>
			row.textContent?.trim()
		);
		expect(rows.some((text) => text?.includes('Invited Board'))).toBe(true);
		expect(screen.container.querySelector('a[href="/b/board-in-space"]')).not.toBeNull();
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
