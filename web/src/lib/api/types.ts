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
