export type ToastKind = 'info' | 'success' | 'error';

export type ToastItem = {
	id: number;
	message: string;
	kind: ToastKind;
};

let items = $state<ToastItem[]>([]);
let nextId = 0;

function push(message: string, kind: ToastKind = 'info'): void {
	const id = ++nextId;
	items = [...items, { id, message, kind }];
	setTimeout(() => dismiss(id), 5000);
}

function dismiss(id: number): void {
	items = items.filter((item) => item.id !== id);
}

export const toasts = {
	get items() {
		return items;
	},
	push,
	dismiss
};
