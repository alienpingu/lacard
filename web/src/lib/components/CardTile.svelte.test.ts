import { userEvent } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';

import type { Card } from '$lib/api/types';
import type { BoardStore } from '$lib/stores/board.svelte';

import CardTile from './CardTile.svelte';

function card(id: string, title: string, overrides: Partial<Card> = {}): Card {
	return {
		id,
		board_id: 'board',
		title,
		description: '',
		position: 1024,
		descendant_estimate: 0,
		descendant_count: 0,
		comment_count: 0,
		done: false,
		blocked: false,
		created_by: 'user',
		created_at: '',
		updated_at: '',
		...overrides
	};
}

describe('CardTile sub-card collapse preference', () => {
	it('starts collapsed when the board preference is collapsed and still toggles manually', async () => {
		const child = card('child', 'Child card', { parent_id: 'parent' });
		const parent = card('parent', 'Parent card', {
			children: [child],
			descendant_count: 1
		});
		const store = {
			boardId: 'board',
			subcardsCollapsed: true,
			member: () => undefined,
			findCard: () => null,
			updateCard: async () => {}
		} as unknown as BoardStore;

		const screen = await render(CardTile, {
			props: { card: parent },
			context: new Map([['board', store]])
		});

		const toggle = screen.container.querySelector<HTMLButtonElement>('.children-toggle')!;
		expect(toggle.getAttribute('aria-expanded')).toBe('false');
		expect(screen.container.textContent).not.toContain('Child card');

		toggle.click();
		await expect.poll(() => toggle.getAttribute('aria-expanded')).toBe('true');
		expect(screen.container.textContent).toContain('Child card');
	});
});

describe('CardTile context menu', () => {
	function menuStore() {
		const cloneCard = vi.fn(() => Promise.resolve(card('copy', 'Copy')));
		const deleteCard = vi.fn(() => Promise.resolve());
		const archiveCard = vi.fn(() => Promise.resolve());
		const unarchiveCard = vi.fn(() => Promise.resolve());
		const store = {
			boardId: 'board',
			subcardsCollapsed: false,
			member: () => undefined,
			findCard: () => null,
			customFields: [],
			updateCard: () => Promise.resolve(),
			cloneCard,
			deleteCard,
			archiveCard,
			unarchiveCard
		} as unknown as BoardStore;
		return { store, cloneCard, deleteCard, archiveCard, unarchiveCard };
	}

	it('opens on right-click, clamps in the viewport and closes on Escape', async () => {
		const { store } = menuStore();
		const screen = await render(CardTile, {
			props: { card: card('a', 'Alpha') },
			context: new Map([['board', store]])
		});
		const article = screen.container.querySelector('article.card')!;
		article.dispatchEvent(
			new MouseEvent('contextmenu', {
				bubbles: true,
				cancelable: true,
				clientX: window.innerWidth - 2,
				clientY: window.innerHeight - 2
			})
		);

		await expect.poll(() => screen.container.querySelector('[role="menu"]')).not.toBeNull();
		const menu = screen.container.querySelector<HTMLElement>('[role="menu"]')!;
		const rect = menu.getBoundingClientRect();
		expect(rect.right).toBeLessThanOrEqual(window.innerWidth);
		expect(rect.bottom).toBeLessThanOrEqual(window.innerHeight);

		await userEvent.keyboard('{Escape}');
		await expect.poll(() => screen.container.querySelector('[role="menu"]')).toBeNull();
	});

	it('copies, shares and deletes through the accessible menu button', async () => {
		const { store, cloneCard, deleteCard } = menuStore();
		const writeText = vi.fn(() => Promise.resolve());
		Object.defineProperty(navigator, 'clipboard', {
			configurable: true,
			value: { writeText }
		});
		vi.stubGlobal('confirm', () => true);
		const screen = await render(CardTile, {
			props: { card: card('a', 'Alpha') },
			context: new Map([['board', store]])
		});
		const trigger = screen.container.querySelector<HTMLButtonElement>('.card-menu-trigger')!;
		await userEvent.click(trigger);
		await expect.poll(() => screen.container.querySelector('[role="menu"]')).not.toBeNull();
		const copyItem = Array.from(
			screen.container.querySelectorAll<HTMLButtonElement>('[role="menuitem"]')
		).find((item) => item.textContent?.includes('Copy card'))!;
		await userEvent.click(copyItem);
		await expect.poll(() => cloneCard.mock.calls.length).toBe(1);
		expect(cloneCard).toHaveBeenCalledWith('a');

		await userEvent.click(trigger);
		const shareItem = Array.from(
			screen.container.querySelectorAll<HTMLButtonElement>('[role="menuitem"]')
		).find((item) => item.textContent?.includes('Share link'))!;
		await userEvent.click(shareItem);
		await expect.poll(() => writeText.mock.calls.length).toBe(1);
		expect(writeText).toHaveBeenCalledWith(`${window.location.origin}/b/board/c/a`);

		await userEvent.click(trigger);
		const deleteItem = Array.from(
			screen.container.querySelectorAll<HTMLButtonElement>('[role="menuitem"]')
		).find((item) => item.textContent?.includes('Delete card'))!;
		await userEvent.click(deleteItem);
		await expect.poll(() => deleteCard.mock.calls.length).toBe(1);
		expect(deleteCard).toHaveBeenCalledWith('a');
		vi.unstubAllGlobals();
	});
});

function archivedMenuStore() {
	const archiveCard = vi.fn(() => Promise.resolve());
	const unarchiveCard = vi.fn(() => Promise.resolve());
	const store = {
		boardId: 'board',
		subcardsCollapsed: false,
		member: () => undefined,
		findCard: () => null,
		customFields: [],
		updateCard: async () => {},
		cloneCard: vi.fn(),
		deleteCard: vi.fn(),
		archiveCard,
		unarchiveCard
	} as unknown as BoardStore;
	return { store, archiveCard, unarchiveCard };
}

describe('CardTile archived state', () => {
	it('offers archive and restore actions and renders archived styling', async () => {
		const { store, archiveCard, unarchiveCard } = archivedMenuStore();
		const screen = await render(CardTile, {
			props: { card: card('a', 'Alpha') },
			context: new Map([['board', store]])
		});
		await userEvent.click(screen.container.querySelector<HTMLButtonElement>('.card-menu-trigger')!);
		const archiveItem = Array.from(
			screen.container.querySelectorAll<HTMLButtonElement>('[role="menuitem"]')
		).find((item) => item.textContent?.includes('Archive card'))!;
		await userEvent.click(archiveItem);
		await expect.poll(() => archiveCard.mock.calls.length).toBe(1);
		expect(archiveCard).toHaveBeenCalledWith('a');

		await screen.rerender({
			card: card('a', 'Alpha', { archived_at: '2026-12-23T00:00:00Z' }),
			archived: true
		});
		expect(screen.container.querySelector('.archived-badge')?.textContent).toBe('Archived');
		const restore = screen.container.querySelector<HTMLButtonElement>('.restore-button')!;
		await userEvent.click(restore);
		await expect.poll(() => unarchiveCard.mock.calls.length).toBe(1);
		expect(unarchiveCard).toHaveBeenCalledWith('a');
	});
});
