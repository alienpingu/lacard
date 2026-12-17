import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';

import type { Member } from '$lib/api/types';
import type { BoardStore } from '$lib/stores/board.svelte';

import BoardShare from './BoardShare.svelte';

const member: Member = {
	user_id: 'bob',
	email: 'bob@example.com',
	display_name: 'Bob',
	role: 'member',
	joined_at: ''
};

function boardStore(role: string, addMember = vi.fn(() => Promise.resolve(member))): BoardStore {
	return {
		board: { role },
		addMember
	} as unknown as BoardStore;
}

describe('BoardShare', () => {
	it('is only available to the board owner', async () => {
		const screen = await render(BoardShare, {
			context: new Map([['board', boardStore('member')]])
		});

		expect(screen.container.querySelector('button')).toBeNull();
	});

	it('adds the entered email and closes after success', async () => {
		const addMember = vi.fn(() => Promise.resolve(member));
		const screen = await render(BoardShare, {
			context: new Map([['board', boardStore('owner', addMember)]])
		});

		await screen.getByRole('button', { name: 'Share board' }).click();
		await screen.getByRole('textbox', { name: 'Email address' }).fill('bob@example.com');
		await screen.getByRole('button', { name: 'Add member' }).click();

		await expect.poll(() => addMember.mock.calls.length).toBe(1);
		expect(addMember).toHaveBeenCalledWith('bob@example.com');
		await expect.poll(() => screen.container.querySelector('#board-share-form')).toBeNull();
	});

	it('closes on outside click and Escape, but not on inside clicks', async () => {
		const screen = await render(BoardShare, {
			context: new Map([['board', boardStore('owner')]])
		});

		await screen.getByRole('button', { name: 'Share board' }).click();
		const panel = screen.container.querySelector<HTMLElement>('#board-share-form')!;
		const input = screen.getByRole('textbox', { name: 'Email address' });
		panel.click();
		await input.click();
		expect(screen.container.querySelector('#board-share-form')).not.toBeNull();

		const outside = document.createElement('button');
		document.body.append(outside);
		try {
			outside.click();
			await expect.poll(() => screen.container.querySelector('#board-share-form')).toBeNull();
		} finally {
			outside.remove();
		}

		await screen.getByRole('button', { name: 'Share board' }).click();
		expect(screen.container.querySelector('#board-share-form')).not.toBeNull();
		window.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }));
		await expect.poll(() => screen.container.querySelector('#board-share-form')).toBeNull();
	});

	it('keeps the email and form open when adding fails', async () => {
		const addMember = vi.fn(() => Promise.reject(new Error('user not found')));
		const screen = await render(BoardShare, {
			context: new Map([['board', boardStore('owner', addMember)]])
		});

		await screen.getByRole('button', { name: 'Share board' }).click();
		await screen.getByRole('textbox', { name: 'Email address' }).fill('missing@example.com');
		await screen.getByRole('button', { name: 'Add member' }).click();

		await expect.poll(() => addMember.mock.calls.length).toBe(1);
		const input = screen.container.querySelector<HTMLInputElement>('input[type="email"]');
		expect(input?.value).toBe('missing@example.com');
		expect(screen.container.querySelector('#board-share-form')).not.toBeNull();
	});
});
