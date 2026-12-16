<script lang="ts">
	import { onMount } from 'svelte';

	import Icon from '$lib/components/Icon.svelte';
	import Spinner from '$lib/components/Spinner.svelte';
	import { session } from '$lib/stores/session.svelte';
	import { toasts } from '$lib/stores/toast.svelte';

	type AdminUser = {
		id: string;
		email: string;
		display_name: string;
		is_admin: boolean;
		disabled_at?: string;
		created_at: string;
	};

	let users = $state<AdminUser[]>([]);
	let query = $state('');
	let loading = $state(true);
	let error = $state<string | null>(null);
	let busy = $state(false);
	let newEmail = $state('');
	let newName = $state('');
	let newPassword = $state('');
	let newAdmin = $state(false);

	const isAdmin = $derived(Boolean(session.user?.is_admin));

	onMount(() => {
		if (isAdmin) void load();
		else loading = false;
	});

	async function load(): Promise<void> {
		loading = true;
		error = null;
		try {
			const params = query.trim() ? `?q=${encodeURIComponent(query.trim())}` : '';
			const response = await fetch(`/api/v1/admin/users${params}`, { credentials: 'include' });
			if (!response.ok) throw new Error(`Could not load users (${response.status})`);
			const data = (await response.json()) as { items?: AdminUser[] };
			users = data.items ?? [];
		} catch (err) {
			error = err instanceof Error ? err.message : 'Could not load users';
		} finally {
			loading = false;
		}
	}

	async function createUser(event: SubmitEvent): Promise<void> {
		event.preventDefault();
		if (busy) return;
		busy = true;
		error = null;
		try {
			const response = await fetch('/api/v1/admin/users', {
				method: 'POST',
				credentials: 'include',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify({
					email: newEmail.trim(),
					display_name: newName.trim(),
					password: newPassword,
					is_admin: newAdmin
				})
			});
			if (!response.ok) throw new Error(`Could not create user (${response.status})`);
			newEmail = '';
			newName = '';
			newPassword = '';
			newAdmin = false;
			toasts.push('User created.', 'success');
			await load();
		} catch (err) {
			error = err instanceof Error ? err.message : 'Could not create user';
		} finally {
			busy = false;
		}
	}

	async function updateUser(user: AdminUser, patch: Record<string, unknown>): Promise<void> {
		busy = true;
		error = null;
		try {
			const response = await fetch(`/api/v1/admin/users/${user.id}`, {
				method: 'PATCH',
				credentials: 'include',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify(patch)
			});
			if (!response.ok) throw new Error(`Could not update user (${response.status})`);
			await load();
		} catch (err) {
			error = err instanceof Error ? err.message : 'Could not update user';
		} finally {
			busy = false;
		}
	}

	function resetPassword(user: AdminUser): void {
		const password = prompt(`New password for ${user.email} (at least 12 characters)`);
		if (!password) return;
		if (password.length < 12) {
			toasts.push('Password must be at least 12 characters.', 'error');
			return;
		}
		void updateUser(user, { password });
	}

	function renameUser(user: AdminUser): void {
		const name = prompt('Display name', user.display_name);
		if (!name || name.trim() === user.display_name) return;
		void updateUser(user, { display_name: name.trim() });
	}
</script>

<svelte:head>
	<title>Admin · LaCard</title>
</svelte:head>

<div class="page">
	<header class="page-head">
		<div>
			<p class="eyebrow">Administration</p>
			<h1>User management</h1>
			<p class="sub">Create accounts, disable access, and manage admin roles.</p>
		</div>
	</header>

	{#if !isAdmin}
		<div class="error" role="alert">You do not have access to the admin section.</div>
	{:else}
		<form class="create" onsubmit={createUser}>
			<input
				type="email"
				bind:value={newEmail}
				placeholder="Email"
				aria-label="New user email"
				required
			/>
			<input
				bind:value={newName}
				placeholder="Display name"
				aria-label="New user display name"
				required
			/>
			<input
				type="password"
				bind:value={newPassword}
				placeholder="Password (min 12)"
				aria-label="New user password"
				minlength="12"
				required
			/>
			<label class="check">
				<input type="checkbox" bind:checked={newAdmin} /> Admin
			</label>
			<button type="submit" class="primary" disabled={busy}>Create user</button>
		</form>

		<form
			class="search"
			onsubmit={(event) => {
				event.preventDefault();
				void load();
			}}
		>
			<Icon name="search" size={15} />
			<input bind:value={query} placeholder="Search users" aria-label="Search users" />
			<button type="submit">Search</button>
		</form>

		{#if error}<p class="error" role="alert">{error}</p>{/if}

		{#if loading}
			<div class="state"><Spinner /><span>Loading users…</span></div>
		{:else if users.length === 0}
			<p class="empty">No users found.</p>
		{:else}
			<div class="users">
				{#each users as user (user.id)}
					<article class="user-row" class:disabled={user.disabled_at}>
						<div class="who">
							<h2>{user.display_name}</h2>
							<p>{user.email}</p>
						</div>
						<div class="badges">
							{#if user.is_admin}<span class="badge admin">admin</span>{/if}
							{#if user.disabled_at}<span class="badge disabled">disabled</span>{/if}
						</div>
						<div class="actions">
							<button
								type="button"
								disabled={busy}
								onclick={() => void updateUser(user, { is_admin: !user.is_admin })}
							>
								{user.is_admin ? 'Demote' : 'Make admin'}
							</button>
							<button type="button" disabled={busy} onclick={() => renameUser(user)}>Rename</button>
							<button type="button" disabled={busy} onclick={() => resetPassword(user)}>
								Reset password
							</button>
							<button
								type="button"
								class:danger={!user.disabled_at}
								disabled={busy}
								onclick={() => void updateUser(user, { disabled: !user.disabled_at })}
							>
								{user.disabled_at ? 'Enable' : 'Disable'}
							</button>
						</div>
					</article>
				{/each}
			</div>
		{/if}
	{/if}
</div>

<style>
	.page {
		display: flex;
		flex-direction: column;
		gap: 16px;
		max-width: 1000px;
		margin: 0 auto;
		padding: 28px 24px 40px;
	}

	.eyebrow {
		margin: 0 0 4px;
		font-size: 0.66rem;
		font-weight: 600;
		letter-spacing: 0.16em;
		text-transform: uppercase;
		opacity: 0.45;
	}

	h1 {
		margin: 0;
		font-size: clamp(1.6rem, 3vw, 2.2rem);
		letter-spacing: -0.035em;
	}

	.sub {
		margin: 6px 0 0;
		font-size: 0.8rem;
		opacity: 0.55;
	}

	.create,
	.search {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 8px;
		padding: 12px;
		border: 1px solid var(--lacard-border);
		border-radius: 10px;
		background: var(--lacard-surface);
	}

	.create input:not([type='checkbox']) {
		flex: 1;
		min-width: 150px;
	}

	.search input {
		flex: 1;
		min-width: 160px;
	}

	.check {
		display: inline-flex;
		align-items: center;
		gap: 5px;
		font-size: 0.78rem;
	}

	button {
		min-height: 32px;
		padding: 5px 10px;
		border: 1px solid var(--lacard-border);
		border-radius: 7px;
		background: transparent;
		color: inherit;
		font-size: 0.75rem;
	}

	button:hover:not(:disabled) {
		background: var(--lacard-hover);
	}

	.primary {
		border-color: transparent;
		background: var(--element-active-color);
		color: var(--container-backdrop-color);
		font-weight: 600;
	}

	.users {
		display: flex;
		flex-direction: column;
		gap: 8px;
	}

	.user-row {
		display: flex;
		align-items: center;
		gap: 14px;
		flex-wrap: wrap;
		padding: 12px 14px;
		border: 1px solid var(--lacard-border);
		border-radius: 10px;
		background: var(--lacard-surface);
	}

	.user-row.disabled {
		opacity: 0.6;
	}

	.who {
		flex: 1;
		min-width: 180px;
	}

	.who h2 {
		margin: 0;
		font-size: 0.9rem;
	}

	.who p {
		margin: 2px 0 0;
		font-size: 0.74rem;
		opacity: 0.55;
	}

	.badges {
		display: flex;
		gap: 5px;
	}

	.badge {
		padding: 2px 6px;
		border-radius: 999px;
		font-size: 0.65rem;
		text-transform: uppercase;
		letter-spacing: 0.06em;
		background: color-mix(in srgb, currentColor 12%, transparent);
	}

	.badge.admin {
		color: var(--element-active-color);
	}

	.badge.disabled {
		color: var(--alert-error-color, #ff5630);
	}

	.actions {
		display: flex;
		flex-wrap: wrap;
		gap: 5px;
	}

	.actions .danger {
		color: var(--alert-error-color, #ff5630);
	}

	.error {
		padding: 10px 12px;
		border: 1px solid color-mix(in srgb, var(--alert-error-color, #ff5630) 45%, transparent);
		border-radius: 8px;
		background: color-mix(in srgb, var(--alert-error-color, #ff5630) 9%, transparent);
		font-size: 0.8rem;
	}

	.state {
		display: flex;
		align-items: center;
		justify-content: center;
		gap: 8px;
		padding: 30px;
		font-size: 0.8rem;
		opacity: 0.7;
	}

	.empty {
		padding: 24px;
		text-align: center;
		opacity: 0.6;
	}
</style>
