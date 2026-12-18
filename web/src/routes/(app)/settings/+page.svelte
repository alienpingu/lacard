<script lang="ts">
	import { goto } from '$app/navigation';
	import { onMount } from 'svelte';

	import { api, errorMessage, unwrap } from '$lib/api/client';
	import type {
		NotificationPreference,
		Token,
		TokenCreateResponse,
		TokenListResponse
	} from '$lib/api/types';
	import Avatar from '$lib/components/Avatar.svelte';
	import Icon from '$lib/components/Icon.svelte';
	import Spinner from '$lib/components/Spinner.svelte';
	import { cursorSettings } from '$lib/stores/cursorSettings.svelte';
	import { session } from '$lib/stores/session.svelte';
	import { theme, type Theme } from '$lib/stores/theme.svelte';
	import { toasts } from '$lib/stores/toast.svelte';

	let tokens = $state<Token[]>([]);
	let loading = $state(true);
	let tokenError = $state<string | null>(null);

	let name = $state('cli');
	let scopeRead = $state(true);
	let scopeWrite = $state(true);
	let expires = $state('90');
	let creating = $state(false);
	let created = $state<string | null>(null);
	let preferences = $state<NotificationPreference[]>([]);
	let pushSupported = $state(false);
	let pushConfigured = $state(false);
	let pushEnabled = $state(false);
	let pushBusy = $state(false);
	let pushNote = $state<string | null>(null);
	let avatarDraft = $state('');
	let avatarSaving = $state(false);
	let avatarError = $state<string | null>(null);
	let avatarLoaded = false;

	$effect(() => {
		if (avatarLoaded || !session.user) return;
		avatarDraft = session.user.avatar_url ?? '';
		avatarLoaded = true;
	});

	async function saveAvatar(event: SubmitEvent): Promise<void> {
		event.preventDefault();
		if (avatarSaving) return;
		avatarSaving = true;
		avatarError = null;
		try {
			const updated = await session.updateAvatar(avatarDraft.trim());
			avatarDraft = updated.avatar_url ?? '';
			toasts.push('Profile image updated.', 'success');
		} catch (err) {
			avatarError = errorMessage(err);
		} finally {
			avatarSaving = false;
		}
	}

	async function clearAvatar(): Promise<void> {
		if (avatarSaving) return;
		avatarSaving = true;
		avatarError = null;
		try {
			const updated = await session.updateAvatar('');
			avatarDraft = updated.avatar_url ?? '';
			toasts.push('Profile image cleared.', 'success');
		} catch (err) {
			avatarError = errorMessage(err);
		} finally {
			avatarSaving = false;
		}
	}

	const notificationLabels: Record<string, string> = {
		assigned: 'Assigned to a card',
		due_today: 'Card due today',
		overdue: 'Card overdue',
		comment: 'New comment on my card',
		mention: 'Mentioned in a card or comment',
		board_added: 'Added to a board',
		blocking_completed: 'Blocking card completed',
		board_chat: 'New messages in board chat (opt-in)',
		space_chat: 'New messages in space chat (opt-in)'
	};

	const dateFormat = new Intl.DateTimeFormat(undefined, {
		month: 'short',
		day: 'numeric',
		year: 'numeric'
	});

	onMount(() => {
		cursorSettings.load();
		void loadTokens();
		void loadPreferences();
		void loadPush();
	});

	function urlBase64ToUint8Array(base64: string): Uint8Array<ArrayBuffer> {
		const padding = '='.repeat((4 - (base64.length % 4)) % 4);
		const normalized = (base64 + padding).replace(/-/g, '+').replace(/_/g, '/');
		const raw = atob(normalized);
		const bytes = new Uint8Array(new ArrayBuffer(raw.length));
		for (let index = 0; index < raw.length; index += 1) {
			bytes[index] = raw.charCodeAt(index);
		}
		return bytes;
	}

	async function pushKey(): Promise<string> {
		const response = await fetch('/api/v1/push/public-key', { credentials: 'include' });
		if (!response.ok) return '';
		const data = (await response.json()) as { enabled?: boolean; public_key?: string };
		pushConfigured = Boolean(data.enabled && data.public_key);
		return data.public_key ?? '';
	}

	async function loadPush(): Promise<void> {
		const key = await pushKey().catch(() => '');
		if (!key) return;
		if (!('serviceWorker' in navigator) || !('PushManager' in window)) return;
		pushSupported = true;
		try {
			const registration = await navigator.serviceWorker.ready;
			pushEnabled = Boolean(await registration.pushManager.getSubscription());
		} catch {
			pushEnabled = false;
		}
	}

	async function enablePush(): Promise<void> {
		if (!pushSupported || pushBusy) return;
		pushBusy = true;
		pushNote = null;
		try {
			const permission = await Notification.requestPermission();
			if (permission !== 'granted') {
				pushNote = 'Permission was denied by the browser.';
				return;
			}
			const key = await pushKey();
			if (!key) {
				pushNote = 'Push is not configured on this server.';
				return;
			}
			const registration = await navigator.serviceWorker.ready;
			const subscription =
				(await registration.pushManager.getSubscription()) ??
				(await registration.pushManager.subscribe({
					userVisibleOnly: true,
					applicationServerKey: urlBase64ToUint8Array(key)
				}));
			const payload = subscription.toJSON() as {
				endpoint?: string;
				keys?: { p256dh?: string; auth?: string };
			};
			const response = await fetch('/api/v1/push/subscriptions', {
				method: 'POST',
				credentials: 'include',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify({
					endpoint: payload.endpoint,
					keys: payload.keys,
					user_agent: navigator.userAgent
				})
			});
			if (!response.ok) throw new Error(`Could not register this device (${response.status})`);
			pushEnabled = true;
		} catch (err) {
			pushNote = err instanceof Error ? err.message : 'Could not enable notifications';
		} finally {
			pushBusy = false;
		}
	}

	async function disablePush(): Promise<void> {
		if (pushBusy) return;
		pushBusy = true;
		pushNote = null;
		try {
			const registration = await navigator.serviceWorker.ready;
			const subscription = await registration.pushManager.getSubscription();
			if (subscription) {
				await fetch('/api/v1/push/subscriptions', {
					method: 'DELETE',
					credentials: 'include',
					headers: { 'Content-Type': 'application/json' },
					body: JSON.stringify({ endpoint: subscription.endpoint })
				});
				await subscription.unsubscribe();
			}
			pushEnabled = false;
		} catch (err) {
			pushNote = err instanceof Error ? err.message : 'Could not disable notifications';
		} finally {
			pushBusy = false;
		}
	}

	async function loadPreferences(): Promise<void> {
		try {
			const response = await fetch('/api/v1/notifications/preferences', {
				credentials: 'include'
			});
			if (!response.ok) return;
			const data = (await response.json()) as { items: NotificationPreference[] };
			preferences = data.items ?? [];
		} catch {
			// Preferences are optional; defaults stay enabled.
		}
	}

	async function togglePreference(kind: string, enabled: boolean): Promise<void> {
		preferences = preferences.map((item) => (item.kind === kind ? { ...item, enabled } : item));
		try {
			const response = await fetch('/api/v1/notifications/preferences', {
				method: 'PUT',
				credentials: 'include',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify({ items: [{ kind, enabled }] })
			});
			if (response.ok) {
				const data = (await response.json()) as { items: NotificationPreference[] };
				preferences = data.items ?? preferences;
			}
		} catch {
			toasts.push('Could not save notification preference', 'error');
		}
	}

	async function loadTokens(): Promise<void> {
		loading = true;
		tokenError = null;
		try {
			const data = await unwrap<TokenListResponse>(await api.GET('/v1/auth/tokens'));
			tokens = data.items ?? [];
		} catch (err) {
			tokenError = errorMessage(err);
		} finally {
			loading = false;
		}
	}

	async function createToken(event: SubmitEvent): Promise<void> {
		event.preventDefault();
		creating = true;
		created = null;
		const scopes = [scopeRead ? 'read' : '', scopeWrite ? 'write' : ''].filter(Boolean);
		try {
			const data = await unwrap<TokenCreateResponse>(
				await api.POST('/v1/auth/tokens', {
					body: {
						name: name.trim() || 'token',
						scopes,
						expires_in_days: Number(expires)
					}
				})
			);
			created = data.token;
			await loadTokens();
		} catch (err) {
			toasts.push(errorMessage(err), 'error');
		} finally {
			creating = false;
		}
	}

	async function revokeToken(token: Token): Promise<void> {
		if (!confirm(`Revoke the token “${token.name}”?`)) return;
		try {
			await unwrap(
				await api.DELETE('/v1/auth/tokens/{tokenID}', {
					params: { path: { tokenID: token.id } }
				})
			);
			await loadTokens();
			toasts.push('Token revoked', 'success');
		} catch (err) {
			toasts.push(errorMessage(err), 'error');
		}
	}

	async function copyToken(): Promise<void> {
		if (!created) return;
		try {
			await navigator.clipboard.writeText(created);
			toasts.push('Token copied', 'success');
		} catch {
			toasts.push('Could not copy automatically; select the token text.', 'error');
		}
	}

	function changeTheme(event: Event): void {
		theme.set((event.currentTarget as HTMLSelectElement).value as Theme);
	}

	async function signOut(): Promise<void> {
		await session.logout();
		await goto('/login');
	}

	function scopeLabel(token: Token): string {
		return (token.scopes ?? []).join(', ') || 'none';
	}

	function expiryLabel(token: Token): string {
		return token.expires_at ? dateFormat.format(new Date(token.expires_at)) : 'Never';
	}
</script>

<svelte:head>
	<title>Settings · LaCard</title>
</svelte:head>

<div class="page">
	<header class="page-head">
		<div>
			<p class="eyebrow">Account</p>
			<h1>Settings</h1>
			<p class="sub">Appearance, personal access tokens, and session.</p>
		</div>
	</header>

	<section class="card">
		<h2>Profile</h2>
		<div class="profile">
			<div class="profile-id">
				<Avatar name={session.user?.display_name ?? '?'} imageUrl={avatarDraft.trim()} size={44} />
				<div>
					<strong>{session.user?.display_name}</strong>
					<p>{session.user?.email}</p>
				</div>
			</div>
			<button type="button" class="danger-outline" onclick={signOut}>
				<Icon name="logout" size={15} /> Sign out
			</button>
		</div>
		<form class="avatar-form" onsubmit={saveAvatar}>
			<label class="field" for="profile-avatar-url">
				<span>Profile image URL</span>
				<input
					id="profile-avatar-url"
					type="url"
					bind:value={avatarDraft}
					placeholder="https://example.com/avatar.png"
					maxlength="2048"
					aria-label="Profile image URL"
				/>
			</label>
			<div class="avatar-actions">
				<button type="submit" class="primary" disabled={avatarSaving}>
					{avatarSaving ? 'Saving…' : 'Save image'}
				</button>
				{#if session.user?.avatar_url}
					<button
						type="button"
						class="danger-outline"
						disabled={avatarSaving}
						onclick={clearAvatar}
					>
						Clear
					</button>
				{/if}
			</div>
			<p class="help">Paste a link to a square image (http/https). Leave empty to use initials.</p>
			{#if avatarError}<p class="avatar-error" role="alert">{avatarError}</p>{/if}
		</form>
	</section>

	<section class="card">
		<h2>Appearance</h2>
		<label class="field">
			<span>Theme</span>
			<select value={theme.value} onchange={changeTheme}>
				{#each theme.groups as group (group.label)}
					<optgroup label={group.label}>
						{#each group.options as option (option)}
							<option value={option}>{theme.label(option)}</option>
						{/each}
					</optgroup>
				{/each}
			</select>
		</label>
		<p class="help">
			OpenBridge palettes plus classic editor schemes: bright and day for light, dusk and night for
			dark, and thirteen classic themes.
		</p>
	</section>

	<section class="card">
		<h2>Live cursors</h2>
		<label class="field row-field">
			<span>Send my cursor to other members</span>
			<input
				type="checkbox"
				checked={cursorSettings.send}
				onchange={(event) => cursorSettings.setSend(event.currentTarget.checked)}
			/>
		</label>
		<label class="field row-field">
			<span>Show other members' cursors</span>
			<input
				type="checkbox"
				checked={cursorSettings.receive}
				onchange={(event) => cursorSettings.setReceive(event.currentTarget.checked)}
			/>
		</label>
	</section>

	<section class="card">
		<h2>Notifications</h2>
		<div class="push-block">
			<div>
				<strong>Device notifications</strong>
				<p class="help">
					{#if pushEnabled}
						Enabled on this device, even when the tab is closed.
					{:else if pushSupported && pushConfigured}
						Get native notifications from this app, including the installed web app.
					{:else if pushSupported}
						Push is not configured on this server.
					{:else}
						This browser does not support push notifications.
					{/if}
				</p>
			</div>
			{#if pushSupported && pushConfigured}
				<button
					type="button"
					disabled={pushBusy}
					onclick={() => void (pushEnabled ? disablePush() : enablePush())}
				>
					{pushEnabled ? 'Disable' : 'Enable'}
				</button>
			{/if}
		</div>
		{#if pushNote}<p class="help" role="status">{pushNote}</p>{/if}
		{#if preferences.length === 0}
			<p class="help">Notification preferences are unavailable.</p>
		{:else}
			{#each preferences as preference (preference.kind)}
				<label class="field row-field">
					<span>{notificationLabels[preference.kind] ?? preference.kind}</span>
					<input
						type="checkbox"
						checked={preference.enabled}
						onchange={(event) =>
							void togglePreference(preference.kind, event.currentTarget.checked)}
					/>
				</label>
			{/each}
		{/if}
	</section>

	<section class="card">
		<div class="card-head">
			<div>
				<h2>Personal access tokens</h2>
				<p class="help">Use a token for the CLI or MCP server. Tokens are shown once.</p>
			</div>
		</div>

		{#if created}
			<div class="created">
				<strong>Copy this token now.</strong>
				<p>It will not be shown again.</p>
				<div class="token-value">
					<code>{created}</code>
					<button type="button" class="small" onclick={copyToken}>
						<Icon name="copy" size={14} /> Copy
					</button>
				</div>
				<button type="button" class="link" onclick={() => (created = null)}>Done</button>
			</div>
		{/if}

		<form class="token-form" onsubmit={createToken}>
			<label class="field">
				<span>Name</span>
				<input bind:value={name} maxlength="80" placeholder="laptop" />
			</label>
			<fieldset>
				<legend>Scopes</legend>
				<label class="check"><input type="checkbox" bind:checked={scopeRead} /> read</label>
				<label class="check"><input type="checkbox" bind:checked={scopeWrite} /> write</label>
			</fieldset>
			<label class="field">
				<span>Expiry</span>
				<select bind:value={expires}>
					<option value="30">30 days</option>
					<option value="90">90 days</option>
					<option value="365">1 year</option>
					<option value="0">Never</option>
				</select>
			</label>
			<button type="submit" class="primary" disabled={creating}>
				{creating ? 'Creating…' : 'Create token'}
			</button>
		</form>

		<div class="tokens">
			{#if loading}
				<div class="state"><Spinner /><span>Loading tokens…</span></div>
			{:else if tokenError}
				<div class="error">{tokenError}</div>
			{:else if tokens.length === 0}
				<p class="empty">No tokens yet.</p>
			{:else}
				<ul>
					{#each tokens as token (token.id)}
						<li>
							<div class="token-main">
								<div>
									<strong>{token.name}</strong>
									<span class="prefix">{token.prefix}…</span>
								</div>
								<p>
									{scopeLabel(token)} · created {dateFormat.format(new Date(token.created_at))} · expires
									{expiryLabel(token)}
								</p>
							</div>
							<button
								type="button"
								class="icon-button"
								aria-label={`Revoke ${token.name}`}
								onclick={() => revokeToken(token)}
							>
								<Icon name="trash" size={15} />
							</button>
						</li>
					{/each}
				</ul>
			{/if}
		</div>
	</section>
</div>

<style>
	.page {
		display: flex;
		flex-direction: column;
		gap: 16px;
		max-width: 820px;
		margin: 0 auto;
		padding: 28px 24px 48px;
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
		font-size: clamp(1.7rem, 4vw, 2.4rem);
		letter-spacing: -0.04em;
		line-height: 1.05;
	}

	.sub {
		margin: 6px 0 0;
		font-size: 0.8rem;
		opacity: 0.55;
	}

	.card {
		padding: 20px;
		border: 1px solid var(--lacard-border);
		border-radius: 12px;
		background: var(--lacard-surface);
	}

	.card h2 {
		margin: 0 0 12px;
		font-size: 0.95rem;
		letter-spacing: -0.015em;
	}

	.push-block {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 14px;
		padding-bottom: 12px;
		margin-bottom: 12px;
		border-bottom: 1px solid var(--lacard-border);
	}

	.push-block strong {
		font-size: 0.86rem;
	}

	.push-block button {
		padding: 6px 14px;
		border: 1px solid var(--lacard-border-strong);
		border-radius: 8px;
		background: transparent;
		color: inherit;
		font: inherit;
		font-size: 0.78rem;
		white-space: nowrap;
	}

	.push-block button:hover {
		background: var(--lacard-hover);
	}

	.profile {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 14px;
	}

	.profile-id {
		display: flex;
		align-items: center;
		gap: 10px;
		min-width: 0;
	}

	.avatar-form {
		display: flex;
		flex-direction: column;
		gap: 8px;
		margin-top: 14px;
		padding-top: 12px;
		border-top: 1px solid var(--lacard-border);
	}

	.avatar-actions {
		display: flex;
		align-items: center;
		gap: 8px;
		flex-wrap: wrap;
	}

	.avatar-error {
		margin: 0;
		color: var(--alert-error-color, #ff5630);
		font-size: 0.74rem;
	}

	.profile strong {
		font-size: 0.9rem;
	}

	.profile p {
		margin: 3px 0 0;
		font-size: 0.78rem;
		opacity: 0.55;
	}

	.field {
		display: flex;
		flex-direction: column;
		gap: 6px;
		font-size: 0.76rem;
	}

	.row-field {
		flex-direction: row;
		align-items: center;
		justify-content: space-between;
	}

	.row-field input[type='checkbox'] {
		width: auto;
		height: 18px;
		accent-color: var(--element-active-color);
	}

	.field > span {
		opacity: 0.6;
	}

	.field select,
	.field input {
		min-height: 38px;
	}

	.help {
		margin: 8px 0 0;
		font-size: 0.74rem;
		line-height: 1.5;
		opacity: 0.5;
	}

	.card-head {
		display: flex;
		align-items: flex-start;
		justify-content: space-between;
		gap: 12px;
	}

	.card-head .help {
		margin-top: 2px;
	}

	.primary {
		min-height: 38px;
		padding: 7px 14px;
		border: 0;
		border-radius: 8px;
		background: var(--element-active-color);
		color: var(--container-backdrop-color);
		font-size: 0.8rem;
		font-weight: 600;
	}

	.primary:disabled {
		opacity: 0.55;
	}

	.danger-outline {
		display: inline-flex;
		align-items: center;
		gap: 6px;
		padding: 6px 10px;
		border: 1px solid var(--lacard-border);
		border-radius: 7px;
		background: transparent;
		color: inherit;
		font-size: 0.76rem;
	}

	.danger-outline:hover {
		border-color: color-mix(in srgb, var(--alert-error-color, #ff5630) 45%, transparent);
		color: var(--alert-error-color, #ff5630);
	}

	.created {
		margin-bottom: 16px;
		padding: 12px;
		border: 1px solid color-mix(in srgb, var(--alert-success-color, #36b37e) 45%, transparent);
		border-radius: 9px;
		background: color-mix(in srgb, var(--alert-success-color, #36b37e) 8%, transparent);
	}

	.created strong {
		font-size: 0.82rem;
	}

	.created p {
		margin: 3px 0 9px;
		font-size: 0.76rem;
		opacity: 0.65;
	}

	.token-value {
		display: flex;
		align-items: center;
		gap: 8px;
	}

	.token-value code {
		flex: 1;
		min-width: 0;
		padding: 8px 9px;
		border: 1px solid var(--lacard-border);
		border-radius: 7px;
		background: var(--container-backdrop-color);
		font-size: 0.74rem;
		overflow-x: auto;
		white-space: nowrap;
	}

	.small {
		display: inline-flex;
		align-items: center;
		gap: 5px;
		min-height: 32px;
		padding: 5px 9px;
		border: 1px solid var(--lacard-border);
		border-radius: 7px;
		background: transparent;
		color: inherit;
		font-size: 0.74rem;
		white-space: nowrap;
	}

	.link {
		margin-top: 9px;
		padding: 0;
		border: 0;
		background: transparent;
		color: inherit;
		font-size: 0.74rem;
		text-decoration: underline;
		opacity: 0.7;
	}

	.token-form {
		display: grid;
		grid-template-columns: 1.2fr auto 0.8fr auto;
		align-items: end;
		gap: 12px;
		padding: 14px 0 18px;
		border-bottom: 1px solid var(--lacard-border);
	}

	fieldset {
		display: flex;
		align-items: center;
		gap: 10px;
		margin: 0;
		padding: 0 0 6px;
		border: 0;
	}

	legend {
		display: none;
	}

	.check {
		display: inline-flex;
		align-items: center;
		gap: 5px;
		font-size: 0.76rem;
		white-space: nowrap;
	}

	.check input {
		width: 15px;
		height: 15px;
		accent-color: var(--alert-success-color, #36b37e);
	}

	.tokens {
		padding-top: 14px;
	}

	.tokens ul {
		display: flex;
		flex-direction: column;
		gap: 4px;
		margin: 0;
		padding: 0;
		list-style: none;
	}

	.tokens li {
		display: flex;
		align-items: center;
		gap: 10px;
		padding: 8px;
		border-radius: 8px;
	}

	.tokens li:hover {
		background: var(--lacard-hover);
	}

	.token-main {
		flex: 1;
		min-width: 0;
	}

	.token-main div {
		display: flex;
		align-items: baseline;
		gap: 8px;
	}

	.token-main strong {
		font-size: 0.82rem;
	}

	.prefix {
		font-size: 0.7rem;
		opacity: 0.45;
	}

	.token-main p {
		margin: 3px 0 0;
		font-size: 0.72rem;
		opacity: 0.5;
	}

	.icon-button {
		display: grid;
		place-items: center;
		width: 30px;
		height: 30px;
		border: 1px solid transparent;
		border-radius: 7px;
		background: transparent;
		color: inherit;
		opacity: 0.55;
	}

	.icon-button:hover {
		opacity: 1;
		border-color: var(--lacard-border);
		color: var(--alert-error-color, #ff5630);
	}

	.state {
		display: flex;
		align-items: center;
		gap: 10px;
		padding: 16px;
		font-size: 0.8rem;
		opacity: 0.65;
	}

	.empty {
		margin: 8px 0;
		font-size: 0.8rem;
		opacity: 0.5;
	}

	.error {
		padding: 10px;
		border: 1px solid color-mix(in srgb, var(--alert-error-color, #ff5630) 45%, transparent);
		border-radius: 8px;
		background: color-mix(in srgb, var(--alert-error-color, #ff5630) 9%, transparent);
		font-size: 0.78rem;
	}

	@media (max-width: 720px) {
		.token-form {
			grid-template-columns: 1fr 1fr;
		}

		.token-form button {
			grid-column: 1 / -1;
		}

		.profile {
			align-items: flex-start;
			flex-direction: column;
		}
	}
</style>
