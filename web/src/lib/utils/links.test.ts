import { describe, expect, it } from 'vitest';

import { isSafeHref, linkify, tokenizeText, trimLink } from './links';

describe('trimLink', () => {
	it('drops sentence punctuation', () => {
		expect(trimLink('https://example.com/a.')).toBe('https://example.com/a');
		expect(trimLink('https://example.com/a,')).toBe('https://example.com/a');
	});

	it('keeps balanced parentheses', () => {
		expect(trimLink('https://en.wikipedia.org/wiki/Go_(language)')).toBe(
			'https://en.wikipedia.org/wiki/Go_(language)'
		);
		expect(trimLink('https://example.com/a)')).toBe('https://example.com/a');
	});

	it('drops an unbalanced closing bracket', () => {
		expect(trimLink('https://example.com/a)')).toBe('https://example.com/a');
	});
});

describe('isSafeHref', () => {
	it('accepts http, https, and mailto', () => {
		expect(isSafeHref('https://example.com')).toBe(true);
		expect(isSafeHref('http://example.com')).toBe(true);
		expect(isSafeHref('mailto:hello@example.com')).toBe(true);
	});

	it('rejects javascript and control characters', () => {
		expect(isSafeHref('javascript:alert(1)')).toBe(false);
		expect(isSafeHref('https://example.com/\u0000')).toBe(false);
	});
});

describe('linkify', () => {
	it('returns plain text when there is no link', () => {
		expect(linkify('just text')).toEqual([{ kind: 'text', text: 'just text' }]);
	});

	it('splits text around a link', () => {
		expect(linkify('see https://example.com/a now')).toEqual([
			{ kind: 'text', text: 'see ' },
			{ kind: 'link', text: 'https://example.com/a', href: 'https://example.com/a' },
			{ kind: 'text', text: ' now' }
		]);
	});

	it('handles multiple links, mailto, and punctuation', () => {
		const tokens = linkify('a https://one.example, b mailto:x@y.z.');
		expect(tokens.filter((token) => token.kind === 'link')).toEqual([
			{ kind: 'link', text: 'https://one.example', href: 'https://one.example' },
			{ kind: 'link', text: 'mailto:x@y.z', href: 'mailto:x@y.z' }
		]);
	});

	it('leaves unsafe schemes as text', () => {
		expect(linkify('javascript:alert(1)')).toEqual([{ kind: 'text', text: 'javascript:alert(1)' }]);
	});

	it('leaves html markup as inert text', () => {
		const tokens = linkify('<script>alert(1)</script>');
		expect(tokens.every((token) => token.kind === 'text')).toBe(true);
	});
});

describe('tokenizeText', () => {
	it('keeps mentions and links in order', () => {
		const tokens = tokenizeText(
			'@[Sam](01a25695-54b5-7c44-a823-2cd260995e28) see https://example.com'
		);
		expect(tokens).toEqual([
			{ kind: 'mention', text: 'Sam' },
			{ kind: 'text', text: ' see ' },
			{ kind: 'link', text: 'https://example.com', href: 'https://example.com' }
		]);
	});

	it('does not treat mention payloads as links', () => {
		const tokens = tokenizeText('@[https://x](01a25695-54b5-7c44-a823-2cd260995e28)');
		expect(tokens).toEqual([{ kind: 'mention', text: 'https://x' }]);
	});
});
