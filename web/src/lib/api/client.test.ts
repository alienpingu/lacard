import { describe, expect, it, vi, afterEach } from 'vitest';

import { fetchWithRetry, MAX_RETRIES, shouldRetry } from './client';

describe('shouldRetry', () => {
	it('retries transient 5xx on GET', () => {
		expect(shouldRetry('GET', 500, 0)).toBe(true);
		expect(shouldRetry('get', 503, 1)).toBe(true);
	});

	it('never retries mutations', () => {
		for (const method of ['POST', 'PUT', 'PATCH', 'DELETE']) {
			expect(shouldRetry(method, 500, 0)).toBe(false);
		}
	});

	it('does not retry client errors', () => {
		expect(shouldRetry('GET', 400, 0)).toBe(false);
		expect(shouldRetry('GET', 404, 0)).toBe(false);
	});

	it('stops after the retry budget', () => {
		expect(shouldRetry('GET', 500, MAX_RETRIES)).toBe(false);
	});
});

describe('fetchWithRetry', () => {
	afterEach(() => {
		vi.unstubAllGlobals();
		vi.restoreAllMocks();
	});

	it('returns the first successful response', async () => {
		const fetchMock = vi.fn().mockResolvedValue(new Response('ok', { status: 200 }));
		vi.stubGlobal('fetch', fetchMock);

		const response = await fetchWithRetry(new Request('http://localhost/api/v1/boards'));

		expect(response.status).toBe(200);
		expect(fetchMock).toHaveBeenCalledTimes(1);
	});

	it('recovers after a transient 500', async () => {
		const fetchMock = vi
			.fn()
			.mockResolvedValueOnce(new Response('boom', { status: 500 }))
			.mockResolvedValueOnce(new Response('ok', { status: 200 }));
		vi.stubGlobal('fetch', fetchMock);

		const response = await fetchWithRetry(new Request('http://localhost/api/v1/boards'));

		expect(response.status).toBe(200);
		expect(fetchMock).toHaveBeenCalledTimes(2);
	});

	it('gives up after the retry budget', async () => {
		const fetchMock = vi.fn().mockResolvedValue(new Response('boom', { status: 500 }));
		vi.stubGlobal('fetch', fetchMock);

		const response = await fetchWithRetry(new Request('http://localhost/api/v1/boards'));

		expect(response.status).toBe(500);
		expect(fetchMock).toHaveBeenCalledTimes(MAX_RETRIES + 1);
	});

	it('does not retry a failed mutation', async () => {
		const fetchMock = vi.fn().mockResolvedValue(new Response('boom', { status: 500 }));
		vi.stubGlobal('fetch', fetchMock);

		await fetchWithRetry(
			new Request('http://localhost/api/v1/boards', { method: 'POST', body: '{}' })
		);

		expect(fetchMock).toHaveBeenCalledTimes(1);
	});
});
