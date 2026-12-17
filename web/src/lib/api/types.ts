import type { components } from './schema';

type Schemas = components['schemas'];

export type User = Schemas['UserDTO'] & { is_admin?: boolean; disabled_at?: string };
export type Board = Schemas['BoardDTO'] & {
	space_id?: string;
	space_position?: number;
	meet_url?: string;
};

export type Space = {
	id: string;
	name: string;
	role: 'owner' | 'admin' | 'member';
	created_by?: string;
	created_at?: string;
	updated_at?: string;
	members?: SpaceMember[];
	boards?: Board[];
};

export type SpaceMember = {
	user_id: string;
	email: string;
	display_name: string;
	role: string;
	joined_at: string;
};

export type BoardInvite = {
	id: string;
	board_id: string;
	email: string;
	role: string;
	expires_at: string;
	accepted_at?: string;
	revoked_at?: string;
	created_at: string;
	status: 'pending' | 'accepted' | 'revoked' | 'expired';
};

export type InviteCreated = { invite: BoardInvite; accept_url: string };

export type UserSuggestion = { id: string; email: string; display_name: string };
export type MemberTag = {
	id: string;
	board_id: string;
	name: string;
	color: string;
	created_at: string;
};

export type MemberTagAssignment = {
	tag_id: string;
	user_id: string;
};

export type Snapshot = Omit<Schemas['SnapshotDTO'], 'board'> & {
	board: Board;
	member_tags?: MemberTag[] | null;
	member_tag_assignments?: MemberTagAssignment[] | null;
};
export type CardTemplate = Schemas['CardTemplateDTO'];
export type CardTemplateNode = Schemas['TemplateNodeDTO'];
export type CardTemplateListResponse = Schemas['CardTemplateListOutputBody'];
export type Column = Schemas['ColumnDTO'];
export type ColumnView = Schemas['ColumnViewDTO'];
export type Card = Schemas['CardDTO'];
export type ChecklistItem = Schemas['ChecklistItemDTO'];
export type Comment = Schemas['CommentDTO'];
export type Tag = Schemas['TagDTO'];
export type Member = Schemas['MemberDTO'];
export type Token = Schemas['TokenDTO'];

export type MeResponse = Schemas['MeOutputBody'];
export type SessionResponse = Schemas['SessionOutputBody'];
export type TokenCreateResponse = Schemas['TokenOutputBody'];
export type TokenListResponse = Schemas['TokensOutputBody'];
export type BoardListResponse = Schemas['BoardListOutputBody'];
export type CardListResponse = Schemas['CardListOutputBody'];

export type CreateCardBody = Schemas['CreateCardInputBody'];
export type UpdateBoardBody = Schemas['UpdateBoardInputBody'];
export type UpdateCardBody = Schemas['UpdateCardInputBody'];
export type MoveCardBody = Schemas['MoveCardInputBody'];
export type MoveColumnBody = Schemas['MoveColumnInputBody'];
export type CreateTokenBody = Schemas['CreateTokenInputBody'];
export type UpdateTagBody = Schemas['UpdateTagInputBody'];
export type UpdateChecklistBody = Schemas['UpdateChecklistInputBody'];
export type UpdateCommentBody = Schemas['UpdateCommentInputBody'];

export type AuthKind = Schemas['AuthStruct']['kind'];

/** Realtime event published to board:<id>. */
export type BoardEvent = {
	v: number;
	type: string;
	board_id: string;
	board_version: number;
	actor_id: string;
	at: string;
	data?: Record<string, unknown>;
};

/** One unique online user derived from Centrifugo presence. */
export type OnlineUser = {
	id: string;
	name: string;
};

/** Live facilitation state broadcast on the board channel. */
export type FacilitationTimer = {
	running: boolean;
	duration_seconds: number;
	ends_at?: string;
	remaining_seconds?: number;
};

export type FacilitationSpotlight = {
	card_id?: string;
	column_id?: string;
};

export type FacilitationState = {
	board_id: string;
	timer: FacilitationTimer;
	locked: boolean;
	private: boolean;
	spotlight?: FacilitationSpotlight;
	updated_at: string;
};

/** One ephemeral cursor from another board member. */
export type LiveCursor = {
	user_id: string;
	display_name: string;
	x: number;
	y: number;
	ts: number;
};

/** One plain-text message in board chat or a direct conversation. */
export type ChatMessage = {
	id: string;
	board_id?: string;
	conversation_id?: string;
	author_id: string;
	author_name: string;
	author_email: string;
	body: string;
	created_at: string;
};

export type ChatPage = {
	messages: ChatMessage[];
	has_more: boolean;
	unread: number;
};

export type DMConversation = {
	id: string;
	peer_id: string;
	peer_name: string;
	peer_email: string;
	unread: number;
	updated_at: string;
};

/** Envelope published to user:<id>. */
export type UserEvent = {
	v: number;
	type: string;
	user_id: string;
	actor_id: string;
	at: string;
	data?: Record<string, unknown>;
};

export type NotificationKind =
	| 'assigned'
	| 'due_today'
	| 'overdue'
	| 'comment'
	| 'mention'
	| 'board_added'
	| 'blocking_completed';

export type Notification = {
	id: string;
	kind: NotificationKind;
	payload: Record<string, unknown>;
	read_at?: string;
	created_at: string;
};

export type NotificationPreference = {
	kind: NotificationKind;
	enabled: boolean;
};
