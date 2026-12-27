import { afterEach, describe, expect, it, vi } from 'vitest';

import type { Board, Snapshot } from '$lib/api/types';

import { BoardStore } from './board.svelte';
import { boards } from './boards.svelte';

function json(body: unknown, status = 200): Response {
	return new Response(JSON.stringify(body), {
		status,
		headers: { 'Content-Type': 'application/json' }
	});
}

const board: Board = {
	id: 'board-1',
	name: 'Roadmap',
	role: 'owner',
	version: 2,
	meet_url: 'https://meet.google.com/abc-defg-hij',
	issue_url: 'https://example.com/issues/new',
	created_at: '',
	updated_at: ''
};

const snapshot: Snapshot = {
	board,
	members: [],
	columns: [],
	tags: [],
	card_count: 0,
	truncated: false,
	custom_fields: [],
	archived_cards: []
};

describe('BoardStore issue link', () => {
	afterEach(() => {
		vi.unstubAllGlobals();
		boards.clear();
	});

	it('saves the board issue link through the board endpoint and reloads the snapshot', async () => {
		const fetchMock = vi.fn((input: RequestInfo | URL, init?: RequestInit) => {
			const request =
				input instanceof Request ? input : new Request(new URL(input, 'http://localhost'), init);
			const url = new URL(request.url);

			if (request.method === 'PATCH' && url.pathname === '/api/v1/boards/board-1') {
				return Promise.resolve(json(board));
			}
			if (url.pathname === '/api/v1/boards/board-1/snapshot') {
				return Promise.resolve(json(snapshot));
			}
			if (url.pathname === '/api/v1/boards') {
				return Promise.resolve(json({ items: [board] }));
			}
			if (url.pathname === '/api/v1/spaces') {
				return Promise.resolve(json({ items: [] }));
			}
			return Promise.resolve(json({ detail: 'not found' }, 404));
		});
		vi.stubGlobal('fetch', fetchMock);

		const store = new BoardStore('board-1');
		await store.setIssueURL('https://example.com/issues/new');

		const patchCall = fetchMock.mock.calls.find(([input, init]) => {
			const method = input instanceof Request ? input.method : init?.method;
			return method === 'PATCH';
		});
		expect(patchCall).toBeDefined();
		expect(JSON.parse(patchCall?.[1]?.body as string)).toEqual({
			issue_url: 'https://example.com/issues/new'
		});
		expect(store.board?.issue_url).toBe('https://example.com/issues/new');
		expect(store.board?.meet_url).toBe('https://meet.google.com/abc-defg-hij');
	});

	it('reports a failed issue link update', async () => {
		vi.stubGlobal(
			'fetch',
			vi.fn(() => Promise.resolve(json({ detail: 'invalid' }, 422)))
		);
		const store = new BoardStore('board-1');

		await expect(store.setIssueURL('javascript:alert(1)')).rejects.toThrow(
			'Could not update issue link (422)'
		);
	});
});
