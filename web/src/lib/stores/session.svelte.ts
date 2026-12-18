import { api, unwrap } from '$lib/api/client';
import type { MeResponse, SessionResponse, User } from '$lib/api/types';
import type { AuthKind } from '$lib/api/types';

import { boards } from './boards.svelte';

let user = $state<User | null>(null);
let kind = $state<AuthKind | ''>('');
let loading = $state(true);
let ready = $state(false);

async function refresh(force = false): Promise<void> {
	if (ready && user && !force) return;

	loading = true;
	try {
		const data = await unwrap<MeResponse>(await api.GET('/v1/auth/me'));
		user = data.user;
		kind = data.auth.kind;
	} catch {
		user = null;
		kind = '';
	} finally {
		loading = false;
		ready = true;
	}
}

async function login(email: string, password: string): Promise<User> {
	const data = await unwrap<SessionResponse>(
		await api.POST('/v1/auth/login', { body: { email, password } })
	);
	user = data.user;
	kind = 'session';
	loading = false;
	ready = true;
	return data.user;
}

async function updateAvatar(avatarUrl: string): Promise<User> {
	const response = await fetch('/api/v1/auth/me', {
		method: 'PATCH',
		credentials: 'include',
		headers: { 'Content-Type': 'application/json' },
		body: JSON.stringify({ avatar_url: avatarUrl })
	});
	if (!response.ok) throw new Error(`Could not update profile image (${response.status})`);
	const data = (await response.json()) as { user: User };
	user = data.user;
	return data.user;
}

async function logout(): Promise<void> {
	try {
		await api.POST('/v1/auth/logout', {});
	} catch {
		// The local session is cleared even if the request failed.
	} finally {
		user = null;
		kind = '';
		ready = true;
		boards.clear();
	}
}

export const session = {
	get user() {
		return user;
	},
	get kind() {
		return kind;
	},
	get loading() {
		return loading;
	},
	get ready() {
		return ready;
	},
	refresh,
	login,
	updateAvatar,
	logout
};
