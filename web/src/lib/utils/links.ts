export type TextToken =
	| { kind: 'text'; text: string }
	| { kind: 'link'; text: string; href: string }
	| { kind: 'mention'; text: string };

const MENTION = /@\[([^\]]*)\]\(([0-9a-fA-F-]{36})\)/g;

// http(s) and mailto only: other schemes stay plain text.
const LINK = /\b(?:https?:\/\/|mailto:)[^\s<>"']+/gi;

const TRAILING_PUNCTUATION = /[.,;:!?'"]+$/;
// Closing punctuation that is far more often prose than part of the URL.
const TRAILING_BRACKETS = /[)\]]+$/;

function count(text: string, char: string): number {
	return [...text].filter((value) => value === char).length;
}

/**
 * Trims punctuation that belongs to the surrounding sentence rather than the
 * URL, while keeping balanced parentheses (Wikipedia-style links).
 */
export function trimLink(raw: string): string {
	let value = raw.replace(TRAILING_PUNCTUATION, '');

	while (value.endsWith(')') && count(value, '(') < count(value, ')')) {
		value = value.slice(0, -1).replace(TRAILING_PUNCTUATION, '');
	}
	while (value.endsWith(']') && count(value, '[') < count(value, ']')) {
		value = value.slice(0, -1).replace(TRAILING_PUNCTUATION, '');
	}

	return value;
}

export function isSafeHref(href: string): boolean {
	const lower = href.toLowerCase();
	if (!lower.startsWith('http://') && !lower.startsWith('https://') && !lower.startsWith('mailto:')) {
		return false;
	}
	return !/[\u0000-\u001f\u007f]/.test(href);
}

/** Splits text into plain and link tokens. Mentions are handled separately. */
export function linkify(text: string): TextToken[] {
	const tokens: TextToken[] = [];
	let last = 0;

	for (const match of text.matchAll(LINK)) {
		const index = match.index ?? 0;
		const href = trimLink(match[0]);
		if (!isSafeHref(href)) continue;

		if (index > last) tokens.push({ kind: 'text', text: text.slice(last, index) });
		tokens.push({ kind: 'link', text: href, href });
		last = index + href.length;
	}

	if (last < text.length) tokens.push({ kind: 'text', text: text.slice(last) });
	return tokens;
}

/**
 * Tokenizes a message for rendering: mention syntax becomes a mention token,
 * URLs inside the remaining text become link tokens. Everything else stays
 * plain text, so the renderer never needs {@html}.
 */
export function tokenizeText(text: string): TextToken[] {
	const tokens: TextToken[] = [];
	let last = 0;

	for (const match of text.matchAll(MENTION)) {
		const index = match.index ?? 0;
		if (index > last) tokens.push(...linkify(text.slice(last, index)));
		tokens.push({ kind: 'mention', text: match[1] });
		last = index + match[0].length;
	}

	if (last < text.length) tokens.push(...linkify(text.slice(last)));
	return tokens;
}
