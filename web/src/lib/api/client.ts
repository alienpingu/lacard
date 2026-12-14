import createClient from 'openapi-fetch';

import type { paths } from './schema';

/** Idempotent requests only are retried, to keep failures transparent. */
export const MAX_RETRIES = 2;
const RETRYABLE_STATUS = new Set([500, 502, 503, 504]);

export function shouldRetry(method: string, status: number, attempt: number): boolean {
	return method.toUpperCase() === 'GET' && RETRYABLE_STATUS.has(status) && attempt < MAX_RETRIES;
}

function backoff(attempt: number): Promise<void> {
	return new Promise((resolve) => setTimeout(resolve, 150 * 2 ** attempt));
}

/** fetch wrapper: retries transient 5xx on GET with exponential backoff. */
export async function fetchWithRetry(request: Request): Promise<Response> {
	let attempt = 0;
	for (;;) {
		const response = await fetch(request.clone());
		if (!shouldRetry(request.method, response.status, attempt)) return response;
		await backoff(attempt);
		attempt += 1;
	}
}

export const api = createClient<paths>({
	baseUrl: '/api',
	credentials: 'include',
	fetch: fetchWithRetry
});

export class ApiError extends Error {
	status: number;
	requestId: string | null;

	constructor(status: number, message: string, requestId: string | null = null) {
		super(message);
		this.name = 'ApiError';
		this.status = status;
		this.requestId = requestId;
	}
}

type Result<T> = {
	data?: T;
	error?: unknown;
	response: Response;
};

/** Unwraps an openapi-fetch result and turns problem+json errors into ApiError. */
// eslint-disable-next-line @typescript-eslint/require-await
export async function unwrap<T>(result: Result<T>): Promise<T> {
	if (result.error || !result.response.ok) {
		const requestId = result.response.headers.get('x-request-id');
		const detail = errorDetail(result.error, result.response.status);
		throw new ApiError(
			result.response.status,
			requestId && result.response.status >= 500 ? `${detail} (request ${requestId})` : detail,
			requestId
		);
	}
	return result.data as T;
}

export function errorDetail(error: unknown, status: number): string {
	if (error && typeof error === 'object') {
		const problem = error as {
			detail?: string;
			title?: string;
			message?: string;
			request_id?: string;
		};
		if (problem.detail) return problem.detail;
		if (problem.title) return problem.title;
		if (problem.message) return problem.message;
	}

	switch (status) {
		case 401:
			return 'Authentication required';
		case 403:
			return 'Permission denied';
		case 404:
			return 'Not found';
		case 409:
			return 'That action conflicts with the current state';
		case 413:
			return 'The request is too large';
		case 422:
			return 'Some fields are invalid';
		case 429:
			return 'Too many attempts; try again shortly';
		default:
			return `Request failed (${status})`;
	}
}

export function errorMessage(error: unknown): string {
	return error instanceof Error ? error.message : 'Something went wrong';
}
