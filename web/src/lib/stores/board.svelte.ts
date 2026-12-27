import { api, ApiError, errorMessage, unwrap } from '$lib/api/client';
import type {
	Board,
	Card,
	Column,
	ColumnView,
	CardTemplate,
	CardTemplateListResponse,
	CreateCardBody,
	Member,
	MoveCardBody,
	MoveColumnBody,
	Snapshot,
	Tag,
	UpdateCardBody,
	UpdateChecklistBody,
	UpdateCommentBody,
	UpdateTagBody,
	BoardEvent,
	BoardInvite,
	InviteCreated,
	UserSuggestion,
	OnlineUser,
	LiveCursor,
	ChatMessage
} from '$lib/api/types';
import { findCardInColumns, flattenCards, noFilters, type BoardFilters } from '$lib/utils/tree';
import type { CalendarView } from '$lib/utils/calendar';
import { SvelteDate } from 'svelte/reactivity';

import { boards } from './boards.svelte';
import { toasts } from './toast.svelte';
import { nextSyncAction } from '$lib/realtime/version';

export type BoardViewMode = 'board' | 'calendar' | 'stats';

async function capError(response: Response, fallback: string): Promise<string> {
	try {
		const data = (await response.json()) as { detail?: string };
		if (typeof data.detail === 'string' && data.detail) return data.detail;
	} catch {
		// Fall back to the HTTP status when the body is not JSON.
	}
	return `${fallback} (${response.status})`;
}

const SUBCARDS_COLLAPSED_PREFIX = 'lacard-subcards-collapsed:';

export function readSubcardsCollapsed(
	boardId: string,
	storage: Pick<Storage, 'getItem'> | null = typeof localStorage !== 'undefined'
		? localStorage
		: null
): boolean {
	if (!storage) return true;
	try {
		return storage.getItem(`${SUBCARDS_COLLAPSED_PREFIX}${boardId}`) !== '0';
	} catch {
		return true;
	}
}

export class BoardStore {
	boardId: string;
	snapshot = $state<Snapshot | null>(null);
	loading = $state(true);
	refreshing = $state(false);
	error = $state<string | null>(null);
	filters = $state<BoardFilters>({ ...noFilters });
	view = $state<BoardViewMode>('board');
	calendarView = $state<CalendarView>('month');
	calendarAnchor = $state<Date>(new SvelteDate());
	saving = $state(false);
	moving = $state(false);
	dragging = $state(false);
	presence = $state<OnlineUser[]>([]);
	subcardsCollapsed = $state(false);
	showArchived = $state(false);
	cursors = $state<Record<string, LiveCursor>>({});
	lastChatMessage = $state<ChatMessage | null>(null);
	templates = $state<CardTemplate[]>([]);
	templatesLoading = $state(false);

	private request = 0;
	private syncTimer: ReturnType<typeof setTimeout> | null = null;
	private pointsResetTimer: ReturnType<typeof setTimeout> | null = null;
	/** Highest event version seen, even while a snapshot is still loading. */
	private highestEventVersion = 0;

	constructor(boardId: string) {
		this.boardId = boardId;
	}

	get board() {
		return this.snapshot?.board ?? null;
	}

	get columns(): ColumnView[] {
		return this.snapshot?.columns ?? [];
	}

	get members(): Member[] {
		return this.snapshot?.members ?? [];
	}

	get tags(): Tag[] {
		return this.snapshot?.tags ?? [];
	}

	get customFields() {
		return this.snapshot?.custom_fields ?? [];
	}

	get archivedCards(): Card[] {
		return this.snapshot?.archived_cards ?? [];
	}

	get pointsCap(): number | null {
		return this.snapshot?.points_cap ?? null;
	}

	get pointsCapMode(): 'warn' | 'block' {
		return (this.snapshot?.points_cap_mode as 'warn' | 'block' | undefined) ?? 'warn';
	}

	get pointsUsage(): number {
		return this.snapshot?.points_usage ?? 0;
	}

	get pointsResetEvery(): number | null {
		return this.snapshot?.points_reset_every ?? null;
	}

	get pointsResetUnit(): 'day' | 'week' | 'month' | '' {
		return (this.snapshot?.points_reset_unit as 'day' | 'week' | 'month' | undefined) ?? '';
	}

	get pointsResetAt(): string | null {
		return this.snapshot?.points_reset_at ?? null;
	}

	get pointsOverCap(): boolean {
		return this.pointsCap !== null && this.pointsUsage > this.pointsCap;
	}

	async open(boardId: string): Promise<void> {
		if (this.boardId === boardId && this.snapshot) return;
		if (this.boardId !== boardId) {
			this.filters = { ...noFilters };
			this.showArchived = false;
			this.view = 'board';
			this.calendarView = 'month';
			this.calendarAnchor = new SvelteDate();
			this.presence = [];
			this.cursors = {};
			this.highestEventVersion = 0;
			this.dragging = false;
			this.moving = false;
		}
		this.boardId = boardId;
		this.subcardsCollapsed = readSubcardsCollapsed(boardId);
		this.snapshot = null;
		this.error = null;
		await this.load();
	}

	setSubcardsCollapsed(value: boolean): void {
		this.subcardsCollapsed = value;
		try {
			localStorage.setItem(`${SUBCARDS_COLLAPSED_PREFIX}${this.boardId}`, value ? '1' : '0');
		} catch {
			// Storage can be unavailable in private mode.
		}
	}

	async load(): Promise<void> {
		const request = ++this.request;
		const hasSnapshot = this.snapshot !== null;
		this.loading = !hasSnapshot;
		this.refreshing = hasSnapshot;
		this.error = null;
		try {
			const data = await unwrap<Snapshot>(
				await api.GET('/v1/boards/{boardID}/snapshot', {
					params: { path: { boardID: this.boardId } }
				})
			);
			if (request !== this.request) return;
			this.snapshot = data;
			this.schedulePointsReset();
			// An event may have arrived while the first snapshot was in flight.
			if (this.highestEventVersion > data.board.version) this.scheduleSync(true);
		} catch (err) {
			if (request !== this.request) return;
			if (err instanceof ApiError && (err.status === 403 || err.status === 404)) {
				this.snapshot = null;
			}
			this.error = errorMessage(err);
		} finally {
			if (request === this.request) {
				this.loading = false;
				this.refreshing = false;
			}
		}
	}

	findCard(cardId: string): Card | null {
		return findCardInColumns(this.columns, cardId);
	}

	sendCursor(x: number, y: number): void {
		void fetch(`/api/v1/boards/${this.boardId}/cursor`, {
			method: 'POST',
			credentials: 'include',
			headers: { 'Content-Type': 'application/json' },
			body: JSON.stringify({ x, y })
		}).catch(() => {
			// Cursor loss is invisible; no retry needed.
		});
	}

	applyEvent(event: BoardEvent): void {
		if (event.board_id !== this.boardId) return;
		if (event.type === 'cursor.moved') {
			const cursor = event.data as unknown as LiveCursor | undefined;
			if (!cursor || !cursor.user_id) return;
			this.cursors = { ...this.cursors, [cursor.user_id]: { ...cursor, ts: Date.now() } };
			return;
		}
		if (event.type === 'chat.message') {
			const message = (event.data as { message?: ChatMessage } | undefined)?.message;
			if (message) this.lastChatMessage = message;
			return;
		}
		if (event.type === 'board.deleted') {
			this.snapshot = null;
			this.error = 'This board was deleted.';
			return;
		}
		if (event.board_version > this.highestEventVersion) {
			this.highestEventVersion = event.board_version;
		}
		const snapshot = this.snapshot;
		if (!snapshot) return;
		const action = nextSyncAction(snapshot.board.version, this.highestEventVersion);
		if (action === 'ignore') return;
		this.scheduleSync(action === 'sync-now');
	}

	scheduleSync(immediate = false): void {
		if (this.syncTimer !== null) clearTimeout(this.syncTimer);
		this.syncTimer = setTimeout(
			() => {
				this.syncTimer = null;
				void this.load();
			},
			immediate ? 0 : 120
		);
	}

	setPresence(users: OnlineUser[]): void {
		this.presence = users;
	}

	dispose(): void {
		if (this.syncTimer !== null) {
			clearTimeout(this.syncTimer);
			this.syncTimer = null;
		}
		if (this.pointsResetTimer !== null) {
			clearTimeout(this.pointsResetTimer);
			this.pointsResetTimer = null;
		}
		this.presence = [];
		this.cursors = {};
		this.lastChatMessage = null;
		this.highestEventVersion = 0;
		this.dragging = false;
		this.moving = false;
	}

	member(userId?: string | null): Member | undefined {
		if (!userId) return undefined;
		return this.members.find((member) => member.user_id === userId);
	}

	async setMeetURL(meetUrl: string): Promise<void> {
		const response = await fetch(`/api/v1/boards/${this.boardId}`, {
			method: 'PATCH',
			credentials: 'include',
			headers: { 'Content-Type': 'application/json' },
			body: JSON.stringify({ meet_url: meetUrl })
		});
		if (!response.ok) throw new Error(`Could not update call link (${response.status})`);
		await this.load();
		await boards.load(true);
	}

	async setIssueURL(issueUrl: string): Promise<void> {
		const response = await fetch(`/api/v1/boards/${this.boardId}`, {
			method: 'PATCH',
			credentials: 'include',
			headers: { 'Content-Type': 'application/json' },
			body: JSON.stringify({ issue_url: issueUrl })
		});
		if (!response.ok) throw new Error(`Could not update issue link (${response.status})`);
		await this.load();
		await boards.load(true);
	}

	async removeMember(userId: string): Promise<void> {
		const response = await fetch(`/api/v1/boards/${this.boardId}/members/${userId}`, {
			method: 'DELETE',
			credentials: 'include'
		});
		if (!response.ok) throw new Error(`Could not remove member (${response.status})`);
		this.presence = this.presence.filter((user) => user.id !== userId);
		await this.load();
	}

	async setBoardPointsCap(settings: {
		points_cap: number | null;
		points_cap_mode: 'warn' | 'block';
		points_reset_every: number | null;
		points_reset_unit: 'day' | 'week' | 'month' | '';
	}): Promise<void> {
		const response = await fetch(`/api/v1/boards/${this.boardId}/points-cap`, {
			method: 'PATCH',
			credentials: 'include',
			headers: { 'Content-Type': 'application/json' },
			body: JSON.stringify(settings)
		});
		if (!response.ok) throw new Error(await capError(response, 'Could not save point caps'));
		await this.load();
	}

	async setColumnPointsCap(columnId: string, pointsCap: number | null): Promise<void> {
		const response = await fetch(`/api/v1/columns/${columnId}/points-cap`, {
			method: 'PATCH',
			credentials: 'include',
			headers: { 'Content-Type': 'application/json' },
			body: JSON.stringify({ points_cap: pointsCap })
		});
		if (!response.ok) throw new Error(await capError(response, 'Could not save column cap'));
		await this.load();
	}

	private schedulePointsReset(): void {
		if (this.pointsResetTimer) {
			clearTimeout(this.pointsResetTimer);
			this.pointsResetTimer = null;
		}
		const resetAt = this.snapshot?.points_reset_at;
		if (!resetAt) return;
		const delay = Date.parse(resetAt) - Date.now();
		if (!Number.isFinite(delay)) return;
		this.pointsResetTimer = setTimeout(
			() => {
				this.pointsResetTimer = null;
				void this.load();
			},
			Math.max(0, Math.min(delay + 800, 2_147_483_647))
		);
	}

	async searchUsers(query: string): Promise<UserSuggestion[]> {
		const value = query.trim();
		if (!value) return [];
		const response = await fetch(
			`/api/v1/boards/${this.boardId}/invite-suggestions?q=${encodeURIComponent(value)}`,
			{ credentials: 'include' }
		);
		if (!response.ok) return [];
		const data = (await response.json()) as { items?: UserSuggestion[] };
		return data.items ?? [];
	}

	async listInvites(): Promise<BoardInvite[]> {
		const response = await fetch(`/api/v1/boards/${this.boardId}/invites`, {
			credentials: 'include'
		});
		if (!response.ok) throw new Error(`Could not load invites (${response.status})`);
		const data = (await response.json()) as { items?: BoardInvite[] };
		return data.items ?? [];
	}

	async createInvite(email: string): Promise<InviteCreated> {
		const response = await fetch(`/api/v1/boards/${this.boardId}/invites`, {
			method: 'POST',
			credentials: 'include',
			headers: { 'Content-Type': 'application/json' },
			body: JSON.stringify({ email })
		});
		if (!response.ok) throw new Error(`Could not create invite (${response.status})`);
		return (await response.json()) as InviteCreated;
	}

	async revokeInvite(inviteId: string): Promise<void> {
		const response = await fetch(`/api/v1/boards/${this.boardId}/invites/${inviteId}`, {
			method: 'DELETE',
			credentials: 'include'
		});
		if (!response.ok) throw new Error(`Could not revoke invite (${response.status})`);
	}

	async regenerateInvite(inviteId: string): Promise<InviteCreated> {
		const response = await fetch(`/api/v1/boards/${this.boardId}/invites/${inviteId}/regenerate`, {
			method: 'POST',
			credentials: 'include'
		});
		if (!response.ok) throw new Error(`Could not regenerate invite (${response.status})`);
		return (await response.json()) as InviteCreated;
	}

	async addMember(email: string): Promise<Member> {
		return this.mutate(async () =>
			unwrap<Member>(
				await api.POST('/v1/boards/{boardID}/members', {
					params: { path: { boardID: this.boardId } },
					body: { email }
				})
			)
		);
	}

	async createColumn(title: string): Promise<Column> {
		return this.mutate(async () =>
			unwrap<Column>(
				await api.POST('/v1/boards/{boardID}/columns', {
					params: { path: { boardID: this.boardId } },
					body: { title }
				})
			)
		);
	}

	async renameBoard(name: string): Promise<void> {
		await this.mutate(async () =>
			unwrap<Board>(
				await api.PATCH('/v1/boards/{boardID}', {
					params: { path: { boardID: this.boardId } },
					body: { name }
				})
			)
		);
		await boards.load(true);
	}

	async loadTemplates(force = false): Promise<void> {
		if (this.templates.length > 0 && !force) return;
		this.templatesLoading = true;
		try {
			const data = await unwrap<CardTemplateListResponse>(
				await api.GET('/v1/boards/{boardID}/templates', {
					params: { path: { boardID: this.boardId } }
				})
			);
			this.templates = data.items ?? [];
		} catch (err) {
			toasts.push(errorMessage(err), 'error');
		} finally {
			this.templatesLoading = false;
		}
	}

	async saveCardTemplate(cardId: string, name: string): Promise<CardTemplate> {
		const template = await unwrap<CardTemplate>(
			await api.POST('/v1/cards/{cardID}/templates', {
				params: { path: { cardID: cardId } },
				body: { name }
			})
		);
		this.templates = [...this.templates.filter((item) => item.id !== template.id), template].sort(
			(a, b) => a.name.localeCompare(b.name)
		);
		return template;
	}

	async instantiateTemplate(templateId: string, columnId: string): Promise<Card> {
		const card = await unwrap<Card>(
			await api.POST('/v1/templates/{templateID}/cards', {
				params: { path: { templateID: templateId } },
				body: { column_id: columnId }
			})
		);
		await this.load();
		return card;
	}

	async deleteTemplate(templateId: string): Promise<void> {
		await unwrap(
			await api.DELETE('/v1/templates/{templateID}', {
				params: { path: { templateID: templateId } }
			})
		);
		this.templates = this.templates.filter((item) => item.id !== templateId);
	}

	async renameColumn(columnId: string, title: string): Promise<void> {
		await this.mutate(async () => {
			await unwrap(
				await api.PATCH('/v1/columns/{columnID}', {
					params: { path: { columnID: columnId } },
					body: { title }
				})
			);
		});
	}

	async deleteColumn(columnId: string): Promise<void> {
		await this.mutate(async () => {
			await unwrap(
				await api.DELETE('/v1/columns/{columnID}', {
					params: { path: { columnID: columnId } }
				})
			);
		});
	}

	async moveColumn(columnId: string, body: MoveColumnBody): Promise<void> {
		await this.mutate(async () => {
			await unwrap(
				await api.POST('/v1/columns/{columnID}/move', {
					params: { path: { columnID: columnId } },
					body
				})
			);
		});
	}

	async createCard(columnId: string, title: string): Promise<Card> {
		const body: CreateCardBody = { column_id: columnId, title };
		return this.mutate(async () =>
			unwrap<Card>(
				await api.POST('/v1/boards/{boardID}/cards', {
					params: { path: { boardID: this.boardId } },
					body
				})
			)
		);
	}

	async createSubCard(parentId: string, title: string): Promise<Card> {
		const body: CreateCardBody = { parent_id: parentId, title };
		return this.mutate(async () =>
			unwrap<Card>(
				await api.POST('/v1/boards/{boardID}/cards', {
					params: { path: { boardID: this.boardId } },
					body
				})
			)
		);
	}

	async updateCard(cardId: string, body: UpdateCardBody): Promise<Card> {
		return this.mutate(async () =>
			unwrap<Card>(
				await api.PATCH('/v1/cards/{cardID}', {
					params: { path: { cardID: cardId } },
					body
				})
			)
		);
	}

	async moveCard(cardId: string, body: MoveCardBody): Promise<Card> {
		this.moving = true;
		try {
			return await this.mutate(async () =>
				unwrap<Card>(
					await api.POST('/v1/cards/{cardID}/move', {
						params: { path: { cardID: cardId } },
						body
					})
				)
			);
		} finally {
			this.moving = false;
		}
	}

	async cloneCard(
		cardId: string,
		options: {
			target_board_id?: string;
			target_column_id?: string;
			target_parent_id?: string;
			include_children?: boolean;
		} = {}
	): Promise<Card> {
		return this.mutate(async () => {
			const response = await fetch(`/api/v1/cards/${cardId}/clone`, {
				method: 'POST',
				credentials: 'include',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify(options)
			});
			if (!response.ok) throw new Error(`Clone failed (${response.status})`);
			return (await response.json()) as Card;
		});
	}

	async deleteCard(cardId: string): Promise<void> {
		await this.mutate(async () => {
			await unwrap(
				await api.DELETE('/v1/cards/{cardID}', { params: { path: { cardID: cardId } } })
			);
		});
	}

	async moveAllCards(columnId: string, targetColumnId: string): Promise<number> {
		return this.mutate(async () => {
			const result = await unwrap<{ count: number }>(
				await api.POST('/v1/columns/{columnID}/cards/move-all', {
					params: { path: { columnID: columnId } },
					body: { target_column_id: targetColumnId }
				})
			);
			return result.count;
		});
	}

	async archiveAllCards(columnId: string): Promise<number> {
		return this.mutate(async () => {
			const result = await unwrap<{ count: number }>(
				await api.POST('/v1/columns/{columnID}/cards/archive-all', {
					params: { path: { columnID: columnId } }
				})
			);
			return result.count;
		});
	}

	async deleteAllCards(columnId: string): Promise<number> {
		return this.mutate(async () => {
			const result = await unwrap<{ count: number }>(
				await api.DELETE('/v1/columns/{columnID}/cards', {
					params: { path: { columnID: columnId } }
				})
			);
			return result.count;
		});
	}

	async archiveCard(cardId: string): Promise<void> {
		await this.mutate(async () => {
			await unwrap(
				await api.POST('/v1/cards/{cardID}/archive', { params: { path: { cardID: cardId } } })
			);
		});
	}

	async unarchiveCard(cardId: string): Promise<void> {
		await this.mutate(async () => {
			await unwrap(
				await api.POST('/v1/cards/{cardID}/unarchive', {
					params: { path: { cardID: cardId } }
				})
			);
		});
	}

	async createCustomField(
		label: string,
		fieldType: 'text' | 'number' | 'formula',
		required = false,
		expression = ''
	): Promise<void> {
		await this.mutate(async () => {
			await unwrap(
				await api.POST('/v1/boards/{boardID}/custom-fields', {
					params: { path: { boardID: this.boardId } },
					body: { label, field_type: fieldType, required, expression }
				})
			);
		});
	}

	async updateCustomField(
		fieldId: string,
		body: {
			label?: string;
			field_type?: 'text' | 'number' | 'formula';
			required?: boolean;
			expression?: string;
		}
	): Promise<void> {
		await this.mutate(async () => {
			await unwrap(
				await api.PATCH('/v1/custom-fields/{fieldID}', {
					params: { path: { fieldID: fieldId } },
					body
				})
			);
		});
	}

	async deleteCustomField(fieldId: string): Promise<void> {
		await this.mutate(async () => {
			await unwrap(
				await api.DELETE('/v1/custom-fields/{fieldID}', {
					params: { path: { fieldID: fieldId } }
				})
			);
		});
	}

	async setCardCustomFieldValue(cardId: string, fieldId: string, value: string): Promise<void> {
		await this.mutate(async () => {
			await unwrap(
				await api.PUT('/v1/cards/{cardID}/custom-fields/{fieldID}', {
					params: { path: { cardID: cardId, fieldID: fieldId } },
					body: { value }
				})
			);
		});
	}

	async setCardAssignees(cardId: string, userIds: string[]): Promise<void> {
		await this.mutate(async () => {
			await unwrap(
				await api.PUT('/v1/cards/{cardID}/assignees', {
					params: { path: { cardID: cardId } },
					body: { user_ids: userIds }
				})
			);
		});
	}

	async setCardTags(cardId: string, tagIds: string[]): Promise<void> {
		await this.mutate(async () => {
			await unwrap(
				await api.PUT('/v1/cards/{cardID}/tags', {
					params: { path: { cardID: cardId } },
					body: { tag_ids: tagIds }
				})
			);
		});
	}

	async addChecklistItem(cardId: string, text: string): Promise<void> {
		await this.mutate(async () => {
			await unwrap(
				await api.POST('/v1/cards/{cardID}/checklist', {
					params: { path: { cardID: cardId } },
					body: { text }
				})
			);
		});
	}

	async updateChecklistItem(itemId: string, body: UpdateChecklistBody): Promise<void> {
		await this.mutate(async () => {
			await unwrap(
				await api.PATCH('/v1/checklist/{itemID}', {
					params: { path: { itemID: itemId } },
					body
				})
			);
		});
	}

	async deleteChecklistItem(itemId: string): Promise<void> {
		await this.mutate(async () => {
			await unwrap(
				await api.DELETE('/v1/checklist/{itemID}', {
					params: { path: { itemID: itemId } }
				})
			);
		});
	}

	async addComment(cardId: string, body: string): Promise<void> {
		await this.mutate(async () => {
			await unwrap(
				await api.POST('/v1/cards/{cardID}/comments', {
					params: { path: { cardID: cardId } },
					body: { body }
				})
			);
		});
	}

	async updateComment(commentId: string, body: UpdateCommentBody): Promise<void> {
		await this.mutate(async () => {
			await unwrap(
				await api.PATCH('/v1/comments/{commentID}', {
					params: { path: { commentID: commentId } },
					body
				})
			);
		});
	}

	async deleteComment(commentId: string): Promise<void> {
		await this.mutate(async () => {
			await unwrap(
				await api.DELETE('/v1/comments/{commentID}', {
					params: { path: { commentID: commentId } }
				})
			);
		});
	}

	async createTag(name: string, color: string): Promise<Tag> {
		return this.mutate(async () =>
			unwrap<Tag>(
				await api.POST('/v1/boards/{boardID}/tags', {
					params: { path: { boardID: this.boardId } },
					body: { name, color }
				})
			)
		);
	}

	async updateTag(tagId: string, body: UpdateTagBody): Promise<Tag> {
		return this.mutate(async () =>
			unwrap<Tag>(
				await api.PATCH('/v1/tags/{tagID}', {
					params: { path: { tagID: tagId } },
					body
				})
			)
		);
	}

	async deleteTag(tagId: string): Promise<void> {
		await this.mutate(async () => {
			await unwrap(await api.DELETE('/v1/tags/{tagID}', { params: { path: { tagID: tagId } } }));
		});
		if (this.filters.tag === tagId) this.filters = { ...this.filters, tag: '' };
	}

	/** Detaches a tag from every card on the board, keeping the tag itself. */
	async removeTagFromAllCards(tagId: string): Promise<number> {
		const affected = flattenCards(this.columns).filter(({ card }) =>
			(card.tags ?? []).some((tag) => tag.id === tagId)
		);
		for (const { card } of affected) {
			const remaining = (card.tags ?? []).map((tag) => tag.id).filter((id) => id !== tagId);
			await unwrap(
				await api.PUT('/v1/cards/{cardID}/tags', {
					params: { path: { cardID: card.id } },
					body: { tag_ids: remaining }
				})
			);
		}
		await this.load();
		return affected.length;
	}

	private async sendHttp(path: string, method: string, body?: unknown): Promise<void> {
		const response = await fetch(path, {
			method,
			credentials: 'include',
			headers: body === undefined ? undefined : { 'Content-Type': 'application/json' },
			body: body === undefined ? undefined : JSON.stringify(body)
		});
		if (!response.ok) throw new Error(`Request failed (${response.status})`);
	}

	private async mutate<T>(action: () => Promise<T>): Promise<T> {
		this.saving = true;
		try {
			const result = await action();
			await this.load();
			return result;
		} catch (err) {
			toasts.push(errorMessage(err), 'error');
			await this.load();
			throw err;
		} finally {
			this.saving = false;
		}
	}
}
