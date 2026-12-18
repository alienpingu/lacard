import { userEvent } from 'vitest/browser';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';

import type { ChatMessage } from '$lib/api/types';

import SpaceChatPanel from './SpaceChatPanel.svelte';

function json(body: unknown, status = 200): Response {
	return new Response(JSON.stringify(body), {
		status,
		headers: { 'Content-Type': 'application/json' }
	});
}

const existing: ChatMessage = {
	id: 'm1',
	space_id: 'space-1',
	author_id: 'user-1',
	author_name: 'Alice',
	author_email: 'alice@example.com',
	body: 'Hello space',
	created_at: new Date().toISOString()
};

describe('SpaceChatPanel', () => {
	afterEach(() => vi.unstubAllGlobals());

	it('loads space chat, marks it read, and posts new messages', async () => {
		const fetchMock = vi.fn((input: RequestInfo | URL, init?: RequestInit) => {
			const url =
				typeof input === 'string' ? input : input instanceof URL ? input.toString() : input.url;
			if (url.endsWith('/api/v1/spaces/space-1/chat/read')) {
				return Promise.resolve(new Response(null, { status: 204 }));
			}
			if (url.endsWith('/api/v1/spaces/space-1/chat?limit=50')) {
				return Promise.resolve(json({ messages: [existing], has_more: false, unread: 2 }));
			}
			if (url.endsWith('/api/v1/spaces/space-1/chat') && init?.method === 'POST') {
				const raw = typeof init.body === 'string' ? init.body : '{}';
				const body = JSON.parse(raw) as { body: string };
				return Promise.resolve(
					json(
						{
							...existing,
							id: 'm2',
							author_id: 'user-2',
							author_name: 'Me',
							author_email: 'me@example.com',
							body: body.body
						},
						201
					)
				);
			}
			return Promise.resolve(json({}, 404));
		});
		vi.stubGlobal('fetch', fetchMock);

		const screen = await render(SpaceChatPanel, { props: { spaceId: 'space-1' } });
		const trigger = screen.container.querySelector<HTMLButtonElement>('.chat-trigger')!;
		expect(trigger.textContent).toContain('Space chat');

		await userEvent.click(trigger);
		await expect.poll(() => screen.container.querySelector('.drawer')).not.toBeNull();
		expect(screen.container.textContent).toContain('Hello space');
		expect(fetchMock).toHaveBeenCalledWith(
			'/api/v1/spaces/space-1/chat/read',
			expect.objectContaining({ method: 'POST' })
		);

		const textarea = screen.container.querySelector<HTMLTextAreaElement>('textarea')!;
		await userEvent.fill(textarea, 'Hi back');
		const send = screen.container.querySelector<HTMLButtonElement>('button.send')!;
		await userEvent.click(send);
		await expect.poll(() => screen.container.textContent).toContain('Hi back');
		expect(fetchMock).toHaveBeenCalledWith(
			'/api/v1/spaces/space-1/chat',
			expect.objectContaining({ method: 'POST' })
		);
	});
});
