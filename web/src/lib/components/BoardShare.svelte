<script lang="ts">
	import { getContext, tick } from 'svelte';

	import type { BoardStore } from '$lib/stores/board.svelte';
	import { toasts } from '$lib/stores/toast.svelte';

	import Icon from './Icon.svelte';

	const store = getContext<BoardStore>('board');

	let sharing = $state(false);
	let email = $state('');
	let submitting = $state(false);
	let input: HTMLInputElement | undefined = $state();
	let trigger: HTMLButtonElement | undefined = $state();

	async function openShare(): Promise<void> {
		sharing = true;
		await tick();
		input?.focus();
	}

	async function closeShare(): Promise<void> {
		if (submitting) return;
		sharing = false;
		email = '';
		await tick();
		trigger?.focus();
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
			toasts.push(`${member.display_name} can now access this board.`, 'success');
			await tick();
			trigger?.focus();
		} catch {
			// The store reports the error; keep the email so it can be corrected.
		} finally {
			submitting = false;
		}
	}

	function handleKeydown(event: KeyboardEvent): void {
		if (event.key !== 'Escape') return;
		event.preventDefault();
		void closeShare();
	}
</script>

{#if store.board?.role === 'owner'}
	<div class="share">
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
							<p>Add an existing account. They will have immediate access.</p>
						</div>
						<button
							type="button"
							class="close"
							aria-label="Close share form"
							disabled={submitting}
							onclick={closeShare}
						>
							<Icon name="close" size={16} />
						</button>
					</div>

					<label>
						<span>Email address</span>
						<input
							bind:this={input}
							bind:value={email}
							type="email"
							autocomplete="email"
							placeholder="collaborator@example.com"
							maxlength="320"
							required
							disabled={submitting}
						/>
					</label>

					<div class="actions">
						<button type="button" disabled={submitting} onclick={closeShare}>Cancel</button>
						<button type="submit" class="primary" disabled={submitting || !email.trim()}>
							{submitting ? 'Adding…' : 'Add member'}
						</button>
					</div>
				</form>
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
		width: min(340px, calc(100vw - 28px));
		padding: 16px;
		border: 1px solid var(--lacard-border-strong);
		border-radius: 12px;
		background: var(--container-section-color);
		box-shadow: 0 18px 48px rgb(0 0 0 / 32%);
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

	label {
		display: flex;
		flex-direction: column;
		gap: 6px;
		font-size: 0.76rem;
		font-weight: 500;
	}

	label span {
		opacity: 0.65;
	}

	input {
		width: 100%;
		min-height: 38px;
	}

	.actions {
		display: flex;
		justify-content: flex-end;
		gap: 7px;
	}

	.actions button {
		min-height: 34px;
		padding: 6px 11px;
		border: 1px solid var(--lacard-border);
		border-radius: 8px;
		background: transparent;
		color: inherit;
		font-size: 0.76rem;
	}

	.actions .primary {
		border-color: transparent;
		background: var(--element-active-color);
		color: var(--container-backdrop-color);
		font-weight: 600;
	}

	button:disabled {
		opacity: 0.55;
		cursor: not-allowed;
	}
</style>
