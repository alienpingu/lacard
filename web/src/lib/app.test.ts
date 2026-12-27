import { describe, expect, it } from 'vitest';

import { APP_NAME, ISSUE_FORM_URL, SOURCE_URL } from './app';

describe('app metadata', () => {
	it('exposes the product name', () => {
		expect(APP_NAME).toBe('LaCard');
	});

	it('links to a source repository', () => {
		expect(SOURCE_URL).toMatch(/^https:\/\//);
		expect(ISSUE_FORM_URL).toBe('https://pipe.solovera.work/form/lacard-issue');
	});
});
