import type { components } from './schema';

type Schemas = components['schemas'];

export type User = Schemas['UserDTO'];
export type Board = Schemas['BoardDTO'];
export type Snapshot = Schemas['SnapshotDTO'];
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

export type FacilitationVoting = {
	active: boolean;
	votes_per_member: number;
	votes: Record<string, Record<string, number>>;
	used?: Record<string, number>;
};

export type FacilitationSpotlight = {
	card_id?: string;
	column_id?: string;
};

export type FacilitationState = {
	board_id: string;
	timer: FacilitationTimer;
	voting: FacilitationVoting;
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
