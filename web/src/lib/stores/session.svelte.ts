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

async function register(email: string, password: string, displayName: string): Promise<User> {
	const data = await unwrap<SessionResponse>(
		await api.POST('/v1/auth/register', {
			body: { email, password, display_name: displayName }
		})
	);
	user = data.user;
	kind = 'session';
	loading = false;
	ready = true;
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
	register,
	logout
};
