const PALETTE = ['#2d7ff9', '#36b37e', '#ff8b00', '#ff5630', '#6554c0', '#00b8d9', '#ffab00'];

export function initials(name: string): string {
	const parts = name.trim().split(/\s+/).filter(Boolean);
	if (parts.length === 0) return '?';
	const first = parts[0]?.[0] ?? '';
	const last = parts.length > 1 ? (parts[parts.length - 1]?.[0] ?? '') : '';
	return (first + last).toUpperCase() || '?';
}

export function avatarColor(seed: string): string {
	let hash = 0;
	for (let index = 0; index < seed.length; index += 1) {
		hash = (hash * 31 + seed.charCodeAt(index)) >>> 0;
	}
	return PALETTE[hash % PALETTE.length];
}
