<script lang="ts">
	import { onMount } from 'svelte';

	import type { BoardStore } from '$lib/stores/board.svelte';
	import { session } from '$lib/stores/session.svelte';

	import Icon from './Icon.svelte';

	let { store }: { store: BoardStore } = $props();

	let open = $state(false);
	let now = $state(Date.now());
	let seconds = $state(300);
	let votesPerMember = $state(3);
	let voteCount = $state(1);
	let voteCard = $state('');
	let spotCard = $state('');
	let spotColumn = $state('');
	let busy = $state(false);
	let error = $state<string | null>(null);

	const owner = $derived(store.board?.role === 'owner');
	const live = $derived(store.facilitation);
	const active = $derived(
		live.timer.running ||
			live.timer.duration_seconds > 0 ||
			live.voting.active ||
			live.locked ||
			live.private ||
			Boolean(live.spotlight)
	);

	const remaining = $derived.by(() => {
		if (live.timer.running && live.timer.ends_at) {
			const left = Math.ceil((new Date(live.timer.ends_at).getTime() - now) / 1000);
			return Math.max(0, left);
		}
		return live.timer.duration_seconds ?? 0;
	});

	const used = $derived(
		live.voting.active
			? Object.values(live.voting.votes[session.user?.id ?? ''] ?? {}).reduce(
					(sum, count) => sum + count,
					0
				)
			: 0
	);

	const cards = $derived(
		store.columns.flatMap((column) =>
			(column.cards ?? []).map((card) => ({ id: card.id, title: card.title, column: column.title }))
		)
	);

	onMount(() => {
		const ticker = window.setInterval(() => (now = Date.now()), 1000);
		return () => window.clearInterval(ticker);
	});

	async function run(action: string, body: Record<string, unknown> = {}): Promise<void> {
		busy = true;
		error = null;
		try {
			await store.controlFacilitation(action, body);
		} catch (err) {
			error = err instanceof Error ? err.message : 'Action failed';
		} finally {
			busy = false;
		}
	}

	function format(secondsLeft: number): string {
		const minutes = Math.floor(secondsLeft / 60);
		return `${minutes}:${String(secondsLeft % 60).padStart(2, '0')}`;
	}
</script>

<div class="facilitation">
	<button
		type="button"
		class="facilitation-trigger"
		class:active
		aria-expanded={open}
		onclick={() => (open = !open)}
	>
		<Icon name="play" size={15} />
		Facilitate
		{#if active}<span class="dot" aria-hidden="true"></span>{/if}
	</button>

	{#if open}
		<div class="panel" role="dialog" aria-label="Facilitation tools">
			<header>
				<h2>Facilitation</h2>
				<button type="button" class="icon" aria-label="Close" onclick={() => (open = false)}>
					<Icon name="close" size={15} />
				</button>
			</header>

			{#if error}<p class="error" role="alert">{error}</p>{/if}

			<section>
				<span class="label">Countdown</span>
				<div class="timer" class:running={live.timer.running}>{format(remaining)}</div>
				{#if owner}
					<div class="row">
						<input
							type="number"
							min="1"
							max="86400"
							bind:value={seconds}
							aria-label="Timer seconds"
						/>
						<button
							type="button"
							disabled={busy}
							onclick={() => run('timer.start', { duration_seconds: seconds })}
						>
							Start
						</button>
						<button
							type="button"
							disabled={busy || !live.timer.running}
							onclick={() => run('timer.pause')}
						>
							Pause
						</button>
						<button type="button" disabled={busy} onclick={() => run('timer.reset')}>
							Reset
						</button>
					</div>
				{/if}
			</section>

			<section>
				<span class="label">Dot voting</span>
				{#if live.voting.active}
					<p class="hint">
						Round active · {live.voting.votes_per_member} votes per member · you used {used}
					</p>
					<div class="row">
						<select bind:value={voteCard} aria-label="Card to vote for">
							<option value="">Choose a card</option>
							{#each cards as card (card.id)}
								<option value={card.id}>{card.column} · {card.title}</option>
							{/each}
						</select>
						<input
							type="number"
							min="1"
							max={live.voting.votes_per_member}
							bind:value={voteCount}
							aria-label="Votes"
						/>
						<button
							type="button"
							disabled={busy || !voteCard}
							onclick={() => run('vote.cast', { card_id: voteCard, count: voteCount })}
						>
							Vote
						</button>
					</div>
					{#if owner}
						<button type="button" class="wide" disabled={busy} onclick={() => run('vote.end')}>
							End voting
						</button>
					{/if}
				{:else if owner}
					<div class="row">
						<input
							type="number"
							min="1"
							max="100"
							bind:value={votesPerMember}
							aria-label="Votes per member"
						/>
						<button
							type="button"
							disabled={busy}
							onclick={() => run('vote.start', { votes_per_member: votesPerMember })}
						>
							Start voting
						</button>
					</div>
				{:else}
					<p class="hint">No voting round.</p>
				{/if}
			</section>

			{#if owner}
				<section>
					<span class="label">Session</span>
					<div class="row toggles">
						<button
							type="button"
							class:on={live.locked}
							disabled={busy}
							onclick={() => run(live.locked ? 'unlock' : 'lock')}
						>
							<Icon name="lock" size={14} />
							{live.locked ? 'Unlock editing' : 'Lock editing'}
						</button>
						<button
							type="button"
							class:on={live.private}
							disabled={busy}
							onclick={() => run(live.private ? 'private.off' : 'private.on')}
						>
							{live.private ? 'Leave private mode' : 'Private mode'}
						</button>
					</div>
				</section>

				<section>
					<span class="label">Open for everyone</span>
					<div class="row">
						<select bind:value={spotCard} aria-label="Card to open for everyone">
							<option value="">Card…</option>
							{#each cards as card (card.id)}
								<option value={card.id}>{card.title}</option>
							{/each}
						</select>
						<button
							type="button"
							disabled={busy || !spotCard}
							onclick={() => run('spotlight.set', { card_id: spotCard })}
						>
							Open
						</button>
					</div>
					<div class="row">
						<select bind:value={spotColumn} aria-label="Column to focus for everyone">
							<option value="">Column…</option>
							{#each store.columns as column (column.id)}
								<option value={column.id}>{column.title}</option>
							{/each}
						</select>
						<button
							type="button"
							disabled={busy || !spotColumn}
							onclick={() => run('spotlight.set', { column_id: spotColumn })}
						>
							Focus
						</button>
					</div>
					{#if live.spotlight}
						<button
							type="button"
							class="wide"
							disabled={busy}
							onclick={() => run('spotlight.clear')}
						>
							Clear focus
						</button>
					{/if}
				</section>

				<button
					type="button"
					class="wide danger"
					disabled={busy}
					onclick={() => run('session.end')}
				>
					End facilitation session
				</button>
			{/if}
		</div>
	{/if}
</div>

<style>
	.facilitation {
		position: relative;
	}

	.facilitation-trigger {
		display: inline-flex;
		align-items: center;
		gap: 6px;
		min-height: 32px;
		padding: 5px 11px;
		border: 1px solid var(--lacard-border);
		border-radius: 8px;
		background: transparent;
		color: inherit;
		font-size: 0.76rem;
	}

	.facilitation-trigger.active {
		background: color-mix(in srgb, var(--element-active-color) 13%, transparent);
		border-color: color-mix(in srgb, var(--element-active-color) 35%, transparent);
	}

	.dot {
		width: 6px;
		height: 6px;
		border-radius: 50%;
		background: var(--alert-success-color, #36b37e);
	}

	.panel {
		position: absolute;
		z-index: 50;
		top: calc(100% + 8px);
		right: 0;
		width: min(340px, 88vw);
		max-height: 70vh;
		overflow-y: auto;
		padding: 14px;
		border: 1px solid var(--lacard-border-strong);
		border-radius: 12px;
		background: var(--container-section-color);
		box-shadow: 0 20px 60px rgb(0 0 0 / 35%);
	}

	header {
		display: flex;
		align-items: center;
		justify-content: space-between;
		margin-bottom: 8px;
	}

	h2 {
		margin: 0;
		font-size: 0.9rem;
		letter-spacing: -0.01em;
	}

	.icon {
		border: 0;
		background: transparent;
		color: inherit;
	}

	section {
		padding: 10px 0;
		border-bottom: 1px solid var(--lacard-border);
	}

	section:last-of-type {
		border-bottom: 0;
	}

	.label {
		display: block;
		margin-bottom: 6px;
		font-size: 0.64rem;
		font-weight: 600;
		letter-spacing: 0.12em;
		text-transform: uppercase;
		opacity: 0.5;
	}

	.timer {
		margin-bottom: 8px;
		font-size: 1.8rem;
		font-variant-numeric: tabular-nums;
		letter-spacing: -0.02em;
	}

	.timer.running {
		color: var(--element-active-color);
	}

	.row {
		display: flex;
		gap: 5px;
		margin-bottom: 5px;
	}

	.row input,
	.row select {
		min-width: 0;
		flex: 1;
	}

	.row input[type='number'] {
		max-width: 78px;
	}

	button {
		min-height: 30px;
		padding: 4px 9px;
		border: 1px solid var(--lacard-border);
		border-radius: 7px;
		background: transparent;
		color: inherit;
		font-size: 0.74rem;
		white-space: nowrap;
	}

	button:hover:not(:disabled) {
		background: var(--lacard-hover);
	}

	button:disabled {
		opacity: 0.45;
	}

	button.on {
		background: color-mix(in srgb, var(--element-active-color) 14%, transparent);
		border-color: color-mix(in srgb, var(--element-active-color) 40%, transparent);
	}

	.toggles button {
		display: inline-flex;
		align-items: center;
		gap: 5px;
		flex: 1;
		justify-content: center;
	}

	.wide {
		width: 100%;
		margin-top: 6px;
	}

	.danger {
		color: var(--alert-error-color, #ff5630);
		border-color: color-mix(in srgb, var(--alert-error-color, #ff5630) 40%, transparent);
	}

	.hint {
		margin: 0 0 6px;
		font-size: 0.74rem;
		opacity: 0.6;
	}

	.error {
		margin: 0 0 8px;
		font-size: 0.76rem;
		color: var(--alert-error-color, #ff5630);
	}
</style>
