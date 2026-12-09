const MENTION = /@\[([^\]]*)\]\(([0-9a-fA-F-]{36})\)/g;

function escapeHtml(value: string): string {
	return value
		.replaceAll('&', '&amp;')
		.replaceAll('<', '&lt;')
		.replaceAll('>', '&gt;')
		.replaceAll('"', '&quot;')
		.replaceAll("'", '&#39;');
}

/** Render mention tokens as safe, escaped @Display Name text. */
export function renderMentions(text: string): string {
	return escapeHtml(text).replace(MENTION, (_match, name: string) => `@${name}`);
}
