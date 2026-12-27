import { userEvent } from 'vitest/browser';
import { describe, expect, it } from 'vitest';
import { render } from 'vitest-browser-svelte';

import type { Member } from '$lib/api/types';
import type { BoardStore } from '$lib/stores/board.svelte';

import MentionTextarea from './MentionTextarea.svelte';

const members: Member[] = [
	{
		user_id: 'u1',
		email: 'alice@example.com',
		display_name: 'Alice Example',
		role: 'owner',
		joined_at: ''
	}
];

describe('MentionTextarea', () => {
	it('inserts a mention token for a suggested member using the supplied member list', async () => {
		const store = { members: [] } as unknown as BoardStore;
		const screen = await render(MentionTextarea, {
			props: { members, rows: 2, placeholder: 'Message', ariaLabel: 'Message' },
			context: new Map([['board', store]])
		});
		const textarea = screen.container.querySelector('textarea')!;
		await userEvent.fill(textarea, 'Hello @al');
		textarea.dispatchEvent(new Event('input', { bubbles: true }));
		await expect.poll(() => screen.container.querySelector('.suggestions')).not.toBeNull();
		const option = screen.container.querySelector<HTMLButtonElement>('.suggestions button')!;
		expect(option.textContent).toContain('Alice Example');
		await userEvent.click(option);
		await expect.poll(() => textarea.value).toContain('@[Alice Example](u1)');
	});
});
