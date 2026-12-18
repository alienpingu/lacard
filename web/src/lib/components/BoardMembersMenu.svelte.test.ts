import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';

import type { Member } from '$lib/api/types';

import BoardMembersMenu from './BoardMembersMenu.svelte';

const owner: Member = {
	user_id: 'owner-1',
	email: 'owner@example.com',
	display_name: 'Owner',
	role: 'owner',
	joined_at: ''
};
const member: Member = {
	user_id: 'member-2',
	email: 'bob@example.com',
	display_name: 'Bob',
	role: 'member',
	joined_at: ''
};

describe('BoardMembersMenu', () => {
	it('lets an owner open the member manager and remove non-owner members', async () => {
		const onRemove = vi.fn();
		const screen = await render(BoardMembersMenu, {
			props: {
				members: [owner, member],
				canManage: true,
				canRemove: (item: Member) => item.role !== 'owner',
				onRemove
			}
		});

		const trigger = screen.container.querySelector<HTMLButtonElement>('button.members-trigger')!;
		expect(trigger.getAttribute('aria-label')).toBe('Manage board members');
		trigger.click();
		await expect.poll(() => screen.container.querySelector('.members-panel')).not.toBeNull();
		expect(screen.container.querySelector('.members-panel')?.textContent).toContain('Bob');
		expect(screen.container.querySelectorAll('button.remove')).toHaveLength(1);

		screen.container.querySelector<HTMLButtonElement>('button.remove')!.click();
		await expect.poll(() => onRemove.mock.calls.length).toBe(1);
		expect(onRemove).toHaveBeenCalledWith(member);
		await expect.poll(() => screen.container.querySelector('.members-panel')).toBeNull();
	});

	it('hides the manager for non-owners', async () => {
		const screen = await render(BoardMembersMenu, {
			props: {
				members: [owner, member],
				canManage: false,
				canRemove: () => true,
				onRemove: vi.fn()
			}
		});
		expect(screen.container.querySelector('button.members-trigger')).toBeNull();
	});
});
