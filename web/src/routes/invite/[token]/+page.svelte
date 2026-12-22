<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { onMount } from 'svelte';

	import { errorMessage } from '$lib/api/client';
	import { session } from '$lib/stores/session.svelte';

	type Preview = {
		board_id: string;
		board_name: string;
		email: string;
		role: string;
		expires_at: string;
	};

	let preview = $state<Preview | null>(null);
	let loading = $state(true);
	let error = $state<string | null>(null);
	let displayName = $state('');
	let password = $state('');
	let submitting = $state(false);
	let needsAccount = $state(false);

	const token = $derived(page.params.token ?? '');

	onMount(() => {
		void load();
	});

	async function load(): Promise<void> {
		loading = true;
		error = null;
		try {
			const response = await fetch(`/api/v1/invites/${encodeURIComponent(token)}`);
			if (!response.ok) {
				const body = (await response.json().catch(() => ({}))) as { detail?: string };
				throw new Error(body.detail || `Invite unavailable (${response.status})`);
			}
			preview = (await response.json()) as Preview;
			needsAccount = !session.user;
		} catch (err) {
			error = errorMessage(err);
		} finally {
			loading = false;
		}
	}

	async function accept(event: SubmitEvent): Promise<void> {
		event.preventDefault();
		if (submitting) return;
		submitting = true;
		error = null;
		try {
			const response = await fetch(`/api/v1/invites/${encodeURIComponent(token)}/accept`, {
				method: 'POST',
				credentials: 'include',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify({
					display_name: needsAccount ? displayName.trim() : '',
					password
				})
			});
			if (!response.ok) {
				const body = (await response.json().catch(() => ({}))) as { detail?: string };
				throw new Error(body.detail || `Could not accept invite (${response.status})`);
			}
			await session.refresh(true);
			await goto(`/b/${preview?.board_id ?? ''}`);
		} catch (err) {
			error = errorMessage(err);
		} finally {
			submitting = false;
		}
	}
</script>

<svelte:head>
	<title>Invitation · LaCard</title>
</svelte:head>

<main class="invite-page">
	<section class="card">
		<a class="brand" href="/">
			<img class="brand-mark" src="/brand/lacard-logo.png" alt="" width="30" height="30" />
			<span>LaCard</span>
		</a>

		{#if loading}
			<p class="muted">Loading invitation…</p>
		{:else if error && !preview}
			<h1>Invitation unavailable</h1>
			<p class="error" role="alert">{error}</p>
			<a class="button" href="/login">Go to sign in</a>
		{:else if preview}
			<header>
				<p class="eyebrow">Board invitation</p>
				<h1>Join {preview.board_name}</h1>
				<p class="muted">
					Invitation for <strong>{preview.email}</strong> · role {preview.role}
				</p>
			</header>

			<form onsubmit={accept}>
				{#if needsAccount || !session.user}
					<label>
						<span>Display name</span>
						<input
							bind:value={displayName}
							autocomplete="name"
							required
							maxlength="80"
							placeholder="Ada Lovelace"
						/>
					</label>
				{/if}
				<label>
					<span>{needsAccount ? 'Create a password' : 'Account password'}</span>
					<input
						type="password"
						bind:value={password}
						autocomplete={needsAccount ? 'new-password' : 'current-password'}
						required
						minlength={needsAccount ? 12 : 1}
						placeholder={needsAccount ? 'At least 12 characters' : 'Your password'}
					/>
				</label>
				{#if error}<p class="error" role="alert">{error}</p>{/if}
				<button type="submit" class="primary" disabled={submitting}>
					{submitting ? 'Accepting…' : 'Accept invitation'}
				</button>
				{#if session.user && session.user.email.toLowerCase() !== preview.email.toLowerCase()}
					<p class="hint">
						Signed in as {session.user.email}. The invitation belongs to {preview.email}.
					</p>
				{/if}
			</form>
		{/if}
	</section>
</main>

<style>
	.invite-page {
		display: grid;
		place-items: center;
		min-height: 100dvh;
		padding: 24px;
	}

	.card {
		width: min(100%, 440px);
		padding: 28px;
		border: 1px solid var(--lacard-border);
		border-radius: 16px;
		background: color-mix(in srgb, var(--container-section-color) 74%, transparent);
		box-shadow: 0 24px 80px color-mix(in srgb, var(--lacard-shadow-color) 22%, transparent);
	}

	.brand {
		display: inline-flex;
		align-items: center;
		gap: 9px;
		margin-bottom: 22px;
		font-weight: 600;
		text-decoration: none;
	}

	.brand-mark {
		display: inline-grid;
		place-items: center;
		object-fit: contain;
		border-radius: 8px;
		background: var(--lacard-surface);
		width: 30px;
		height: 30px;
		border-radius: 9px;
		background: var(--element-active-color);
		color: var(--container-backdrop-color);
		font-weight: 700;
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
		font-size: 1.5rem;
		letter-spacing: -0.03em;
	}

	.muted {
		margin: 8px 0 0;
		font-size: 0.8rem;
		opacity: 0.6;
	}

	form {
		display: flex;
		flex-direction: column;
		gap: 12px;
		margin-top: 18px;
	}

	label {
		display: flex;
		flex-direction: column;
		gap: 5px;
		font-size: 0.78rem;
	}

	label span {
		opacity: 0.65;
	}

	input {
		min-height: 38px;
	}

	.primary,
	.button {
		display: inline-flex;
		align-items: center;
		justify-content: center;
		min-height: 38px;
		padding: 8px 12px;
		border: 0;
		border-radius: 8px;
		background: var(--element-active-color);
		color: var(--container-backdrop-color);
		font-size: 0.8rem;
		font-weight: 600;
		text-decoration: none;
		margin-top: 6px;
	}

	.error {
		margin: 0;
		padding: 9px 11px;
		border: 1px solid color-mix(in srgb, var(--alert-error-color) 45%, transparent);
		border-radius: 8px;
		font-size: 0.78rem;
	}

	.hint {
		margin: 0;
		font-size: 0.72rem;
		opacity: 0.6;
	}
</style>
