import createClient from 'openapi-fetch';

import type { paths } from './schema';

export const api = createClient<paths>({
	baseUrl: '/api',
	credentials: 'include'
});

export class ApiError extends Error {
	status: number;

	constructor(status: number, message: string) {
		super(message);
		this.name = 'ApiError';
		this.status = status;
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
		throw new ApiError(result.response.status, errorDetail(result.error, result.response.status));
	}
	return result.data as T;
}

export function errorDetail(error: unknown, status: number): string {
	if (error && typeof error === 'object') {
		const problem = error as { detail?: string; title?: string; message?: string };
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
