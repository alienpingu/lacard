import { describe, expect, it } from 'vitest';

import { APP_NAME, SOURCE_URL } from './app';

describe('app metadata', () => {
	it('exposes the product name', () => {
		expect(APP_NAME).toBe('LaCard');
	});

	it('links to a source repository', () => {
		expect(SOURCE_URL).toMatch(/^https:\/\//);
	});
});
