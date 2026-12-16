<script lang="ts">
	import { goto } from '$app/navigation';
	import { tick } from 'svelte';
	import { errorMessage } from '$lib/api/client';
	import Icon from '$lib/components/Icon.svelte';
	import Spinner from '$lib/components/Spinner.svelte';
	import { boards } from '$lib/stores/boards.svelte';
	import { toasts } from '$lib/stores/toast.svelte';

	let creating = $state(false);
	let name = $state('');
	let input: HTMLInputElement | undefined = $state();
	let submitting = $state(false);

	const dateFormat = new Intl.DateTimeFormat(undefined, {
		month: 'short',
		day: 'numeric',
		year: 'numeric'
	});

	async function startCreate(): Promise<void> {
		creating = true;
		await tick();
		input?.focus();
	}

	async function removeBoard(board: { id: string; name: string }): Promise<void> {
		if (!confirm(`Delete the board “${board.name}” and all its cards? This cannot be undone.`))
			return;
		try {
			await boards.remove(board.id);
		} catch (err) {
			toasts.push(errorMessage(err), 'error');
		}
	}

	async function createBoard(event: SubmitEvent): Promise<void> {
		event.preventDefault();
		const value = name.trim();
		if (!value) return;
		submitting = true;
		try {
			const board = await boards.create(value);
			name = '';
			creating = false;
			await goto(`/b/${board.id}`);
		} catch (err) {
			toasts.push(errorMessage(err), 'error');
		} finally {
			submitting = false;
		}
	}
</script>

<svelte:head>
	<title>Boards · LaCard</title>
</svelte:head>

<div class="page">
	<header class="page-head">
		<div>
			<p class="eyebrow">Workspace</p>
			<h1>Your boards</h1>
			<p class="sub">{boards.items.length} {boards.items.length === 1 ? 'board' : 'boards'}</p>
		</div>
		<button type="button" class="primary" onclick={startCreate}>
			<Icon name="plus" size={16} /> New board
		</button>
	</header>

	{#if creating}
		<form class="create" onsubmit={createBoard}>
			<input
				bind:this={input}
				bind:value={name}
				maxlength="100"
				placeholder="Board name"
				aria-label="Board name"
			/>
			<button type="submit" class="primary" disabled={submitting}>
				{submitting ? 'Creating…' : 'Create'}
			</button>
			<button
				type="button"
				onclick={() => {
					creating = false;
					name = '';
				}}
			>
				Cancel
			</button>
		</form>
	{/if}

	{#if boards.loading && boards.items.length === 0}
		<div class="state"><Spinner /><span>Loading boards…</span></div>
	{:else if boards.error}
		<div class="error" role="alert">{boards.error}</div>
	{:else if boards.items.length === 0}
		<div class="empty">
			<h2>No boards yet</h2>
			<p>Create a board to start adding columns and cards.</p>
			<button type="button" class="primary" onclick={startCreate}>
				<Icon name="plus" size={16} /> Create your first board
			</button>
		</div>
	{:else}
		<div class="grid">
			{#each boards.items as board (board.id)}
				<div class="board-card-wrap">
					<a class="board-card" href={`/b/${board.id}`}>
						<span class="board-icon" aria-hidden="true">L</span>
						<div>
							<h2>{board.name}</h2>
							<p>
								{board.role === 'owner' ? 'You own this board' : 'Shared with you'} · updated {dateFormat.format(
									new Date(board.updated_at)
								)}
							</p>
						</div>
						<span class="arrow"><Icon name="arrowLeft" size={16} /></span>
					</a>
					{#if board.role === 'owner'}
						<button
							type="button"
							class="card-delete"
							aria-label={`Delete ${board.name}`}
							title="Delete board"
							onclick={() => void removeBoard(board)}
						>
							<Icon name="trash" size={14} />
						</button>
					{/if}
				</div>
			{/each}
		</div>
	{/if}
</div>

<style>
	.page {
		display: flex;
		flex-direction: column;
		gap: 20px;
		max-width: 1100px;
		margin: 0 auto;
		padding: 28px 24px 40px;
	}

	.page-head {
		display: flex;
		align-items: flex-end;
		justify-content: space-between;
		gap: 16px;
		flex-wrap: wrap;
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
		font-size: clamp(1.7rem, 4vw, 2.5rem);
		letter-spacing: -0.04em;
		line-height: 1.05;
	}

	.sub {
		margin: 6px 0 0;
		font-size: 0.8rem;
		opacity: 0.55;
	}

	.primary {
		display: inline-flex;
		align-items: center;
		justify-content: center;
		gap: 7px;
		min-height: 40px;
		padding: 8px 14px;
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

	.create {
		display: flex;
		gap: 8px;
		padding: 12px;
		border: 1px solid var(--lacard-border);
		border-radius: 10px;
		background: var(--lacard-surface);
	}

	.create input {
		flex: 1;
	}

	.create button:not(.primary) {
		padding: 6px 12px;
		border: 1px solid var(--lacard-border);
		border-radius: 8px;
		background: transparent;
		color: inherit;
		font-size: 0.78rem;
	}

	.grid {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(280px, 1fr));
		gap: 14px;
	}

	.board-card-wrap {
		position: relative;
	}

	.card-delete {
		position: absolute;
		top: 10px;
		right: 10px;
		display: inline-grid;
		place-items: center;
		width: 28px;
		height: 28px;
		border: 1px solid var(--lacard-border);
		border-radius: 7px;
		background: var(--lacard-surface);
		color: inherit;
		opacity: 0;
		transition: opacity 120ms ease;
	}

	.board-card-wrap:hover .card-delete,
	.board-card-wrap:focus-within .card-delete {
		opacity: 0.75;
	}

	.card-delete:hover {
		opacity: 1;
		color: var(--alert-error-color, #ff5630);
	}

	.board-card {
		display: flex;
		align-items: center;
		gap: 13px;
		padding: 16px;
		border: 1px solid var(--lacard-border);
		border-radius: 12px;
		background: var(--lacard-surface);
		color: inherit;
		text-decoration: none;
		transition:
			border-color 120ms ease,
			transform 120ms ease;
	}

	.board-card:hover {
		border-color: var(--lacard-border-strong);
		transform: translateY(-1px);
	}

	.board-icon {
		display: grid;
		place-items: center;
		width: 42px;
		height: 42px;
		border-radius: 10px;
		background: color-mix(in srgb, var(--element-active-color) 12%, transparent);
		font-weight: 700;
		flex: none;
	}

	.board-card h2 {
		margin: 0 0 3px;
		font-size: 0.95rem;
		letter-spacing: -0.015em;
	}

	.board-card p {
		margin: 0;
		font-size: 0.72rem;
		opacity: 0.5;
	}

	.arrow {
		margin-left: auto;
		transform: rotate(180deg);
		opacity: 0.3;
	}

	.empty,
	.state {
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 10px;
		padding: 60px 20px;
		border: 1px dashed var(--lacard-border-strong);
		border-radius: 14px;
		text-align: center;
		opacity: 0.8;
	}

	.empty h2 {
		margin: 0;
		font-size: 1.15rem;
	}

	.empty p {
		margin: 0 0 8px;
		font-size: 0.82rem;
		opacity: 0.6;
	}

	.state {
		flex-direction: row;
		justify-content: center;
		font-size: 0.82rem;
	}

	.error {
		padding: 12px;
		border: 1px solid color-mix(in srgb, var(--alert-error-color, #ff5630) 45%, transparent);
		border-radius: 8px;
		background: color-mix(in srgb, var(--alert-error-color, #ff5630) 9%, transparent);
		font-size: 0.82rem;
	}
</style>
