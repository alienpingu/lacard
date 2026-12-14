import { api, errorMessage, unwrap } from '$lib/api/client';
import type { Board, BoardListResponse } from '$lib/api/types';

let items = $state<Board[]>([]);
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
		loaded = true;
		error = null;
	} catch (err) {
		error = errorMessage(err);
	} finally {
		loading = false;
	}
}

async function create(name: string): Promise<Board> {
	const board = await unwrap<Board>(await api.POST('/v1/boards', { body: { name } }));
	await load(true);
	return board;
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
		await unwrap(
			await api.PUT('/v1/boards/order', { body: { board_ids: boardIds } })
		);
	} catch (err) {
		items = previous;
		throw err;
	}
}

function clear(): void {
	items = [];
	loaded = false;
	error = null;
}

export const boards = {
	get items() {
		return items;
	},
	get loading() {
		return loading;
	},
	get error() {
		return error;
	},
	load,
	create,
	update,
	reorder,
	clear
};
