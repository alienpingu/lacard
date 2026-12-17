import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';

import type { Board } from '$lib/api/types';
import { boards } from '$lib/stores/boards.svelte';

import CopyBoardDialog from './CopyBoardDialog.svelte';

const source: Board = {
	id: 'board-1',
	name: 'Roadmap',
	role: 'owner',
	version: 1,
	created_at: '',
	updated_at: ''
};

const copied: Board = {
	id: 'board-2',
	name: 'Roadmap copy',
	role: 'owner',
	version: 0,
	created_at: '',
	updated_at: ''
};

function bodyOf(request?: { init?: RequestInit }): unknown {
	const body = request?.init?.body;
	return typeof body === 'string' ? JSON.parse(body) : null;
}

function json(body: unknown, status = 200): Response {
	return new Response(JSON.stringify(body), {
		status,
		headers: { 'Content-Type': 'application/json' }
	});
}

describe('CopyBoardDialog', () => {
	let requests: { url: string; init?: RequestInit }[] = [];

	beforeEach(async () => {
		boards.clear();
		requests = [];
		vi.stubGlobal(
			'fetch',
			vi.fn((input: RequestInfo | URL, init?: RequestInit) => {
				const url =
					typeof input === 'string' ? input : input instanceof URL ? input.toString() : input.url;
				requests.push({ url, init });
				if (url.endsWith('/v1/boards') && (!init?.method || init.method === 'GET')) {
					return Promise.resolve(json({ items: [] }));
				}
				if (url.endsWith('/v1/spaces')) {
					return Promise.resolve(
						json({
							items: [{ id: 'space-1', name: 'Studio', role: 'owner' }]
						})
					);
				}
				if (url.endsWith('/boards/board-1/copy') && init?.method === 'POST') {
					return Promise.resolve(json(copied, 201));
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

	it('offers "No space" and the caller spaces, and copies into the selected space', async () => {
		const onclose = vi.fn();
		const screen = await render(CopyBoardDialog, {
			props: { board: source, onclose }
		});

		const select = screen.container.querySelector<HTMLSelectElement>('select');
		expect(select).not.toBeNull();
		expect(Array.from(select!.options).map((option) => option.textContent)).toEqual([
			'No space',
			'Studio'
		]);
		expect(screen.container.querySelector<HTMLInputElement>('input')?.value).toBe('Roadmap copy');

		await screen.getByLabelText('Destination space').selectOptions('space-1');
		await screen.getByRole('button', { name: 'Copy board' }).click();

		await expect.poll(() => onclose.mock.calls.length).toBe(1);
		const copyRequest = requests.find((request) => request.url.endsWith('/copy'));
		expect(copyRequest?.url).toBe('/api/v1/boards/board-1/copy');
		expect(bodyOf(copyRequest)).toEqual({
			name: 'Roadmap copy',
			target_space_id: 'space-1'
		});
	});

	it('omits target_space_id when copying to "No space"', async () => {
		const onclose = vi.fn();
		const screen = await render(CopyBoardDialog, {
			props: { board: source, onclose }
		});

		await screen.getByLabelText('Board name').fill('Roadmap Q2');
		await screen.getByRole('button', { name: 'Copy board' }).click();

		await expect.poll(() => onclose.mock.calls.length).toBe(1);
		const copyRequest = requests.find((request) => request.url.endsWith('/copy'));
		expect(bodyOf(copyRequest)).toEqual({ name: 'Roadmap Q2' });
	});

	it('closes from the backdrop and Escape, but not from clicks inside', async () => {
		const onclose = vi.fn();
		const screen = await render(CopyBoardDialog, {
			props: { board: source, onclose }
		});

		const dialog = screen.container.querySelector<HTMLElement>('.dialog')!;
		dialog.click();
		expect(onclose).not.toHaveBeenCalled();

		screen.container.querySelector<HTMLButtonElement>('.backdrop')!.click();
		expect(onclose).toHaveBeenCalledTimes(1);

		window.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }));
		expect(onclose).toHaveBeenCalledTimes(2);
	});
});
