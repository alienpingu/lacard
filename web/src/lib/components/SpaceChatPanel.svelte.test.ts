import { userEvent } from 'vitest/browser';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';

import type { ChatMessage, Member } from '$lib/api/types';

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

const members: Member[] = [
	{
		user_id: 'user-2',
		email: 'alice@example.com',
		display_name: 'Alice Example',
		role: 'owner',
		joined_at: ''
	}
];

function chatFetchMock(): ReturnType<typeof vi.fn> {
	return vi.fn((input: RequestInfo | URL, init?: RequestInit) => {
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
						id: `m-${body.body}`,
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
}

function postBodies(fetchMock: ReturnType<typeof vi.fn>): string[] {
	return fetchMock.mock.calls
		.filter(
			(call) =>
				typeof call[0] === 'string' &&
				call[0].endsWith('/api/v1/spaces/space-1/chat') &&
				(call[1] as RequestInit | undefined)?.method === 'POST'
		)
		.map((call) => {
			const raw = (call[1] as RequestInit).body;
			return (JSON.parse(typeof raw === 'string' ? raw : '{}') as { body: string }).body;
		});
}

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

	it('sends with Enter, keeps Shift+Enter as a newline, and opens mentions above the input', async () => {
		const fetchMock = chatFetchMock();
		vi.stubGlobal('fetch', fetchMock);

		const screen = await render(SpaceChatPanel, {
			props: { spaceId: 'space-1', members }
		});
		await userEvent.click(screen.container.querySelector<HTMLButtonElement>('.chat-trigger')!);
		await expect.poll(() => screen.container.querySelector('.drawer')).not.toBeNull();

		const textarea = screen.container.querySelector<HTMLTextAreaElement>('textarea')!;
		await userEvent.fill(textarea, 'First line');
		textarea.focus();
		await userEvent.keyboard('{Shift>}{Enter}{/Shift}');
		expect(textarea.value).toBe('First line\n');
		expect(postBodies(fetchMock)).toEqual([]);

		await userEvent.keyboard('Second line');
		await userEvent.keyboard('{Enter}');
		await expect.poll(() => postBodies(fetchMock)).toEqual(['First line\nSecond line']);
		expect(textarea.value).toBe('');

		await userEvent.fill(textarea, 'Hello @ali');
		textarea.dispatchEvent(new Event('input', { bubbles: true }));
		await expect.poll(() => screen.container.querySelector('.suggestions')).not.toBeNull();
		const suggestions = screen.container.querySelector<HTMLElement>('.suggestions')!;
		const suggestionBox = suggestions.getBoundingClientRect();
		const textareaBox = textarea.getBoundingClientRect();
		expect(suggestionBox.bottom).toBeLessThanOrEqual(textareaBox.top);

		await userEvent.keyboard('{Enter}');
		await expect.poll(() => textarea.value).toContain('@[Alice Example](user-2)');
		expect(postBodies(fetchMock)).toEqual(['First line\nSecond line']);
	});

	it('keeps the drawer open when Escape only dismisses mention suggestions', async () => {
		vi.stubGlobal('fetch', chatFetchMock());
		const screen = await render(SpaceChatPanel, {
			props: { spaceId: 'space-1', members }
		});
		await userEvent.click(screen.container.querySelector<HTMLButtonElement>('.chat-trigger')!);
		await expect.poll(() => screen.container.querySelector('.drawer')).not.toBeNull();

		const textarea = screen.container.querySelector<HTMLTextAreaElement>('textarea')!;
		await userEvent.fill(textarea, 'Hello @ali');
		textarea.dispatchEvent(new Event('input', { bubbles: true }));
		await expect.poll(() => screen.container.querySelector('.suggestions')).not.toBeNull();

		textarea.focus();
		await userEvent.keyboard('{Escape}');
		await expect.poll(() => screen.container.querySelector('.suggestions')).toBeNull();
		expect(screen.container.querySelector('.drawer')).not.toBeNull();
	});
});
