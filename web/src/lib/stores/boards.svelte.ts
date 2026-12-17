import { api, errorMessage, unwrap } from '$lib/api/client';
import type { Board, BoardListResponse, Space } from '$lib/api/types';

let items = $state<Board[]>([]);
let spaces = $state<Space[]>([]);
let loading = $state(false);
let loaded = $state(false);
let error = $state<string | null>(null);

async function load(force = false): Promise<void> {
	if (loading) return;
	if (loaded && !force) return;

	loading = true;
	try {
		const data = await unwrap<BoardListResponse>(await api.GET('/v1/boards'));
		items = data.items ?? [];
		try {
			const response = await fetch('/api/v1/spaces', { credentials: 'include' });
			if (response.ok) {
				const spaceData = (await response.json()) as { items?: Space[] };
				spaces = spaceData.items ?? [];
			}
		} catch {
			spaces = [];
		}
		loaded = true;
		error = null;
	} catch (err) {
		error = errorMessage(err);
	} finally {
		loading = false;
	}
}

async function create(name: string, spaceId?: string): Promise<Board> {
	const response = await fetch('/api/v1/boards', {
		method: 'POST',
		credentials: 'include',
		headers: { 'Content-Type': 'application/json' },
		body: JSON.stringify(spaceId ? { name, space_id: spaceId } : { name })
	});
	if (!response.ok) throw new Error(`Could not create board (${response.status})`);
	const board = (await response.json()) as Board;
	await load(true);
	return board;
}

async function remove(id: string): Promise<void> {
	const response = await fetch(`/api/v1/boards/${id}`, {
		method: 'DELETE',
		credentials: 'include'
	});
	if (!response.ok) throw new Error(`Could not delete board (${response.status})`);
	items = items.filter((item) => item.id !== id);
}

async function copy(
	id: string,
	options: { name?: string; targetSpaceId?: string } = {}
): Promise<Board> {
	const body: Record<string, string> = {};
	const name = options.name?.trim();
	if (name) body.name = name;
	if (options.targetSpaceId) body.target_space_id = options.targetSpaceId;
	const response = await fetch(`/api/v1/boards/${id}/copy`, {
		method: 'POST',
		credentials: 'include',
		headers: { 'Content-Type': 'application/json' },
		body: JSON.stringify(body)
	});
	if (!response.ok) throw new Error(`Could not copy board (${response.status})`);
	const board = (await response.json()) as Board;
	await load(true);
	return board;
}

async function createSpace(name: string): Promise<Space> {
	const response = await fetch('/api/v1/spaces', {
		method: 'POST',
		credentials: 'include',
		headers: { 'Content-Type': 'application/json' },
		body: JSON.stringify({ name })
	});
	if (!response.ok) throw new Error(`Could not create space (${response.status})`);
	const space = (await response.json()) as Space;
	await load(true);
	return space;
}

async function update(id: string, name: string): Promise<Board> {
	const board = await unwrap<Board>(
		await api.PATCH('/v1/boards/{boardID}', {
			params: { path: { boardID: id } },
			body: { name }
		})
	);
	items = items.map((item) =>
		item.id === board.id ? { ...item, name: board.name, version: board.version } : item
	);
	return board;
}

async function reorder(boardIds: string[]): Promise<void> {
	const previous = items;
	items = boardIds
		.map((id) => previous.find((board) => board.id === id))
		.filter((board): board is Board => Boolean(board));
	try {
		await unwrap(await api.PUT('/v1/boards/order', { body: { board_ids: boardIds } }));
	} catch (err) {
		items = previous;
		throw err;
	}
}

function clear(): void {
	items = [];
	spaces = [];
	loaded = false;
	error = null;
}

export const boards = {
	get items() {
		return items;
	},
	get spaces() {
		return spaces;
	},
	get loading() {
		return loading;
	},
	get error() {
		return error;
	},
	load,
	create,
	copy,
	remove,
	createSpace,
	update,
	reorder,
	clear
};
