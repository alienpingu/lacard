<script lang="ts">
	import { getContext, tick } from 'svelte';

	import type { BoardInvite, InviteCreated, UserSuggestion } from '$lib/api/types';
	import { clickOutside } from '$lib/actions/clickOutside';
	import type { BoardStore } from '$lib/stores/board.svelte';
	import { toasts } from '$lib/stores/toast.svelte';

	import Icon from './Icon.svelte';

	const store = getContext<BoardStore>('board');

	let sharing = $state(false);
	let email = $state('');
	let submitting = $state(false);
	let inviteBusy = $state(false);
	let input: HTMLInputElement | undefined = $state();
	let trigger: HTMLButtonElement | undefined = $state();
	let suggestions = $state<UserSuggestion[]>([]);
	let activeIndex = $state(-1);
	let invites = $state<BoardInvite[]>([]);
	let created = $state<InviteCreated | null>(null);
	let copied = $state(false);
	let searchTimer: ReturnType<typeof setTimeout> | null = null;

	const pendingInvites = $derived(invites.filter((invite) => invite.status !== 'accepted'));

	async function openShare(): Promise<void> {
		sharing = true;
		await tick();
		input?.focus();
		if (typeof store.listInvites === 'function') {
			void store
				.listInvites()
				.then((items) => (invites = items))
				.catch(() => {});
		}
	}

	async function closeShare(): Promise<void> {
		if (!sharing || submitting || inviteBusy) return;
		sharing = false;
		email = '';
		suggestions = [];
		created = null;
		copied = false;
		await tick();
		trigger?.focus();
	}

	function onInput(value: string): void {
		email = value;
		activeIndex = -1;
		if (searchTimer !== null) clearTimeout(searchTimer);
		const query = value.trim();
		if (!query || typeof store.searchUsers !== 'function') {
			suggestions = [];
			return;
		}
		searchTimer = setTimeout(() => {
			void store
				.searchUsers(query)
				.then((items) => {
					suggestions = items;
				})
				.catch(() => {
					suggestions = [];
				});
		}, 160);
	}

	function pickSuggestion(suggestion: UserSuggestion): void {
		email = suggestion.email;
		suggestions = [];
		activeIndex = -1;
		input?.focus();
	}

	function handleInputKeydown(event: KeyboardEvent): void {
		if (suggestions.length === 0) return;
		if (event.key === 'ArrowDown') {
			event.preventDefault();
			activeIndex = (activeIndex + 1) % suggestions.length;
		} else if (event.key === 'ArrowUp') {
			event.preventDefault();
			activeIndex = activeIndex <= 0 ? suggestions.length - 1 : activeIndex - 1;
		} else if (event.key === 'Enter' && activeIndex >= 0) {
			event.preventDefault();
			pickSuggestion(suggestions[activeIndex]);
		} else if (event.key === 'Escape') {
			event.preventDefault();
			suggestions = [];
			activeIndex = -1;
		}
	}

	async function share(event: SubmitEvent): Promise<void> {
		event.preventDefault();
		const value = email.trim();
		if (!value || submitting) return;

		submitting = true;
		try {
			const member = await store.addMember(value);
			sharing = false;
			email = '';
			suggestions = [];
			toasts.push(`${member.display_name} can now access this board.`, 'success');
			await tick();
			trigger?.focus();
		} catch (err) {
			const message = err instanceof Error ? err.message.toLowerCase() : '';
			if (message.includes('not found') && typeof store.createInvite === 'function') {
				await createInviteFor(value);
			}
			// The store reports the error; keep the email so it can be corrected.
		} finally {
			submitting = false;
		}
	}

	async function createInviteFor(value: string): Promise<void> {
		const target = value.trim();
		if (!target || typeof store.createInvite !== 'function') return;
		inviteBusy = true;
		try {
			created = await store.createInvite(target);
			copied = false;
			if (typeof store.listInvites === 'function') {
				invites = await store.listInvites();
			}
			toasts.push(`Invite link created for ${target}.`, 'success');
		} catch (err) {
			toasts.push(err instanceof Error ? err.message : 'Could not create invite', 'error');
		} finally {
			inviteBusy = false;
		}
	}

	async function regenerate(invite: BoardInvite): Promise<void> {
		if (typeof store.regenerateInvite !== 'function') return;
		inviteBusy = true;
		try {
			created = await store.regenerateInvite(invite.id);
			copied = false;
			if (typeof store.listInvites === 'function') invites = await store.listInvites();
		} catch (err) {
			toasts.push(err instanceof Error ? err.message : 'Could not regenerate invite', 'error');
		} finally {
			inviteBusy = false;
		}
	}

	async function revoke(invite: BoardInvite): Promise<void> {
		if (typeof store.revokeInvite !== 'function') return;
		if (!confirm(`Revoke the invite for ${invite.email}?`)) return;
		inviteBusy = true;
		try {
			await store.revokeInvite(invite.id);
			if (typeof store.listInvites === 'function') invites = await store.listInvites();
		} catch (err) {
			toasts.push(err instanceof Error ? err.message : 'Could not revoke invite', 'error');
		} finally {
			inviteBusy = false;
		}
	}

	async function copyLink(): Promise<void> {
		if (!created) return;
		try {
			await navigator.clipboard.writeText(created.accept_url);
			copied = true;
			setTimeout(() => (copied = false), 1800);
		} catch {
			toasts.push('Copy failed; select the link manually.', 'error');
		}
	}

	function handleKeydown(event: KeyboardEvent): void {
		if (event.key !== 'Escape' || !sharing) return;
		event.preventDefault();
		void closeShare();
	}

	function dismiss(): void {
		if (!sharing || submitting || inviteBusy) return;
		sharing = false;
		email = '';
		suggestions = [];
		activeIndex = -1;
		created = null;
		copied = false;
	}
</script>

<svelte:window onkeydown={handleKeydown} />

{#if store.board?.role === 'owner'}
	<div class="share" use:clickOutside={dismiss}>
		<button
			bind:this={trigger}
			type="button"
			class="share-trigger"
			aria-label="Share board"
			aria-expanded={sharing}
			aria-controls="board-share-form"
			onclick={openShare}
		>
			<Icon name="user" size={15} /> Share
		</button>

		{#if sharing}
			<div
				id="board-share-form"
				class="share-form"
				role="dialog"
				aria-label="Share board"
				tabindex="-1"
				onkeydown={handleKeydown}
			>
				<form class="share-fields" onsubmit={share}>
					<div class="share-head">
						<div>
							<h2>Share this board</h2>
							<p>Add an existing account or create a copyable invite link.</p>
						</div>
						<button
							type="button"
							class="close"
							aria-label="Close share form"
							disabled={submitting || inviteBusy}
							onclick={closeShare}
						>
							<Icon name="close" size={16} />
						</button>
					</div>

					<label class="email-field">
						<span>Email address</span>
						<input
							bind:this={input}
							value={email}
							type="email"
							autocomplete="off"
							placeholder="collaborator@example.com"
							maxlength="320"
							required
							disabled={submitting || inviteBusy}
							oninput={(event) => onInput(event.currentTarget.value)}
							onkeydown={handleInputKeydown}
						/>
						{#if suggestions.length > 0}
							<ul id="invite-suggestions" class="suggestions" role="listbox">
								{#each suggestions as suggestion, index (suggestion.id)}
									<li role="presentation">
										<button
											type="button"
											role="option"
											aria-selected={index === activeIndex}
											class:active={index === activeIndex}
											onclick={() => pickSuggestion(suggestion)}
										>
											<span>{suggestion.display_name}</span>
											<small>{suggestion.email}</small>
										</button>
									</li>
								{/each}
							</ul>
						{/if}
					</label>

					<div class="actions">
						<button type="button" disabled={submitting || inviteBusy} onclick={closeShare}>
							Cancel
						</button>
						<button
							type="button"
							disabled={submitting || inviteBusy || !email.trim()}
							onclick={() => void createInviteFor(email)}
						>
							{inviteBusy ? 'Working…' : 'Create invite link'}
						</button>
						<button type="submit" class="primary" disabled={submitting || !email.trim()}>
							{submitting ? 'Adding…' : 'Add member'}
						</button>
					</div>
				</form>

				{#if created}
					<div class="invite-link" role="status">
						<span>Invite link for {created.invite.email}</span>
						<div class="link-row">
							<input readonly value={created.accept_url} aria-label="Invite link" />
							<button type="button" onclick={copyLink}>{copied ? 'Copied' : 'Copy'}</button>
							<a
								href={`mailto:${encodeURIComponent(created.invite.email)}?subject=${encodeURIComponent('You are invited to a LaCard board')}&body=${encodeURIComponent(created.accept_url)}`}
							>
								Email
							</a>
						</div>
					</div>
				{/if}

				{#if pendingInvites.length > 0}
					<div class="pending">
						<h3>Pending invites</h3>
						<ul>
							{#each pendingInvites as invite (invite.id)}
								<li>
									<span>
										<strong>{invite.email}</strong>
										<small>{invite.status}</small>
									</span>
									<span class="invite-actions">
										{#if invite.status !== 'revoked'}
											<button
												type="button"
												disabled={inviteBusy}
												onclick={() => void regenerate(invite)}
											>
												New link
											</button>
										{/if}
										{#if invite.status !== 'revoked'}
											<button
												type="button"
												class="danger"
												disabled={inviteBusy}
												onclick={() => void revoke(invite)}
											>
												Revoke
											</button>
										{/if}
									</span>
								</li>
							{/each}
						</ul>
					</div>
				{/if}
			</div>
		{/if}
	</div>
{/if}

<style>
	.share {
		position: relative;
	}

	.share-trigger {
		display: inline-flex;
		align-items: center;
		justify-content: center;
		gap: 6px;
		min-height: 32px;
		padding: 5px 10px;
		border: 1px solid var(--lacard-border);
		border-radius: 8px;
		background: transparent;
		color: inherit;
		font-size: 0.76rem;
	}

	.share-trigger:hover {
		background: var(--lacard-hover);
	}

	.share-form {
		position: absolute;
		top: calc(100% + 8px);
		right: 0;
		z-index: 30;
		display: flex;
		flex-direction: column;
		gap: 16px;
		width: min(380px, calc(100vw - 28px));
		max-height: 75vh;
		overflow-y: auto;
		padding: 16px;
		border: 1px solid var(--lacard-border-strong);
		border-radius: 12px;
		background: var(--container-section-color);
		box-shadow: 0 18px 48px color-mix(in srgb, var(--lacard-shadow-color) 32%, transparent);
	}

	.share-fields {
		display: flex;
		flex-direction: column;
		gap: 16px;
	}

	.share-head {
		display: flex;
		align-items: flex-start;
		justify-content: space-between;
		gap: 12px;
	}

	h2 {
		margin: 0;
		font-size: 0.95rem;
		letter-spacing: -0.015em;
	}

	h3 {
		margin: 0 0 6px;
		font-size: 0.75rem;
		text-transform: uppercase;
		letter-spacing: 0.08em;
		opacity: 0.55;
	}

	p {
		max-width: 34ch;
		margin: 5px 0 0;
		font-size: 0.75rem;
		line-height: 1.5;
		opacity: 0.58;
	}

	.close {
		display: inline-grid;
		place-items: center;
		width: 28px;
		height: 28px;
		padding: 0;
		border: 0;
		border-radius: 7px;
		background: transparent;
		color: inherit;
		flex: none;
	}

	.close:hover {
		background: var(--lacard-hover);
	}

	.email-field {
		position: relative;
		display: flex;
		flex-direction: column;
		gap: 6px;
		font-size: 0.76rem;
		font-weight: 500;
	}

	.email-field > span {
		opacity: 0.65;
	}

	input {
		width: 100%;
		min-height: 38px;
	}

	.suggestions {
		position: absolute;
		top: calc(100% + 4px);
		left: 0;
		right: 0;
		z-index: 10;
		margin: 0;
		padding: 4px;
		list-style: none;
		border: 1px solid var(--lacard-border-strong);
		border-radius: 8px;
		background: var(--container-section-color);
		box-shadow: 0 12px 30px color-mix(in srgb, var(--lacard-shadow-color) 28%, transparent);
	}

	.suggestions button {
		display: flex;
		flex-direction: column;
		align-items: flex-start;
		width: 100%;
		padding: 7px 8px;
		border: 0;
		border-radius: 6px;
		background: transparent;
		color: inherit;
		text-align: left;
	}

	.suggestions button:hover,
	.suggestions button.active {
		background: var(--lacard-hover);
	}

	.suggestions small,
	.pending small {
		font-size: 0.7rem;
		opacity: 0.55;
	}

	.actions {
		display: flex;
		flex-wrap: wrap;
		justify-content: flex-end;
		gap: 7px;
	}

	.actions button,
	.invite-link button,
	.invite-link a,
	.pending button {
		display: inline-flex;
		align-items: center;
		min-height: 34px;
		padding: 6px 11px;
		border: 1px solid var(--lacard-border);
		border-radius: 8px;
		background: transparent;
		color: inherit;
		font-size: 0.76rem;
		text-decoration: none;
	}

	.actions .primary {
		border-color: transparent;
		background: var(--element-active-color);
		color: var(--container-backdrop-color);
		font-weight: 600;
	}

	.invite-link {
		display: flex;
		flex-direction: column;
		gap: 6px;
		font-size: 0.74rem;
	}

	.link-row {
		display: flex;
		gap: 6px;
	}

	.link-row input {
		min-width: 0;
		flex: 1;
		font-size: 0.7rem;
	}

	.pending ul {
		display: flex;
		flex-direction: column;
		gap: 6px;
		margin: 0;
		padding: 0;
		list-style: none;
	}

	.pending li {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 8px;
		font-size: 0.74rem;
	}

	.pending li > span:first-child {
		display: flex;
		flex-direction: column;
		min-width: 0;
	}

	.invite-actions {
		display: flex;
		gap: 4px;
		flex: none;
	}

	.pending .danger {
		color: var(--alert-error-color);
	}

	button:disabled {
		opacity: 0.55;
		cursor: not-allowed;
	}
</style>
