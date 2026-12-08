<script lang="ts">
	import { api, errorMessage, unwrap } from '$lib/api/client';
	import type { Card, CardListResponse } from '$lib/api/types';
	import BlockedBadge from '$lib/components/BlockedBadge.svelte';
	import DueBadge from '$lib/components/DueBadge.svelte';
	import EstimateBadge from '$lib/components/EstimateBadge.svelte';
	import Icon from '$lib/components/Icon.svelte';
	import Spinner from '$lib/components/Spinner.svelte';
	import StartBadge from '$lib/components/StartBadge.svelte';
	import { boards } from '$lib/stores/boards.svelte';

	type DueFilter = 'all' | 'overdue' | 'today' | 'week';

	const filters: { value: DueFilter; label: string }[] = [
		{ value: 'all', label: 'All' },
		{ value: 'overdue', label: 'Overdue' },
		{ value: 'today', label: 'Today' },
		{ value: 'week', label: 'This week' }
	];

	let due = $state<DueFilter>('all');
	let cards = $state<Card[]>([]);
	let loading = $state(true);
	let error = $state<string | null>(null);
	let request = 0;

	async function load(filter: DueFilter): Promise<void> {
		const id = ++request;
		loading = true;
		error = null;
		try {
			const timezone = Intl.DateTimeFormat().resolvedOptions().timeZone || 'UTC';
			const data = await unwrap<CardListResponse>(
				await api.GET('/v1/me/cards', {
					params: {
						query: {
							due: filter === 'all' ? undefined : filter,
							tz: timezone,
							limit: 100
						}
					}
				})
			);
			if (id !== request) return;
			cards = data.items ?? [];
		} catch (err) {
			if (id !== request) return;
			error = errorMessage(err);
		} finally {
			if (id === request) loading = false;
		}
	}

	$effect(() => {
		const selected = due;
		void load(selected);
	});

	function boardName(boardId: string): string {
		return boards.items.find((board) => board.id === boardId)?.name ?? 'Board';
	}
</script>

<svelte:head>
	<title>My cards · LaCard</title>
</svelte:head>

<div class="page">
	<header class="page-head">
		<div>
			<p class="eyebrow">Assigned to you</p>
			<h1>My cards</h1>
			<p class="sub">
				{cards.length}
				{cards.length === 1 ? 'card' : 'cards'}{due === 'all' ? '' : ` · ${due}`}
			</p>
		</div>
	</header>

	<div class="chips" role="group" aria-label="Due date filter">
		{#each filters as filter (filter.value)}
			<button
				type="button"
				class="chip"
				class:active={due === filter.value}
				onclick={() => (due = filter.value)}
			>
				{filter.label}
			</button>
		{/each}
	</div>

	{#if loading && cards.length === 0}
		<div class="state"><Spinner /><span>Loading your cards…</span></div>
	{:else if error}
		<div class="error" role="alert">{error}</div>
	{:else if cards.length === 0}
		<div class="empty">
			<Icon name="check" size={22} />
			<h2>Nothing here</h2>
			<p>Cards assigned to you will show up in this list.</p>
		</div>
	{:else}
		<ul class="list">
			{#each cards as card (card.id)}
				<li>
					<a class="row" href={`/b/${card.board_id}/c/${card.id}`}>
						<span class="done-mark" class:done={card.done} aria-hidden="true">
							{#if card.done}<Icon name="check" size={12} />{/if}
						</span>
						<span class="title" class:done={card.done}>{card.title}</span>
						<StartBadge {card} />
						<EstimateBadge {card} />
						<BlockedBadge {card} />
						<span class="board">{boardName(card.board_id)}</span>
						{#if card.done}
							<span class="status">Done</span>
						{:else}
							<DueBadge {card} />
						{/if}
					</a>
				</li>
			{/each}
		</ul>
	{/if}
</div>

<style>
	.page {
		display: flex;
		flex-direction: column;
		gap: 18px;
		max-width: 900px;
		margin: 0 auto;
		padding: 28px 24px 44px;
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

	.chips {
		display: flex;
		flex-wrap: wrap;
		gap: 6px;
	}

	.chip {
		min-height: 32px;
		padding: 5px 12px;
		border: 1px solid var(--lacard-border);
		border-radius: 8px;
		background: transparent;
		color: inherit;
		font-size: 0.76rem;
	}

	.chip:hover {
		background: var(--lacard-hover);
	}

	.chip.active {
		background: color-mix(in srgb, var(--element-active-color) 13%, transparent);
		border-color: color-mix(in srgb, var(--element-active-color) 35%, transparent);
		font-weight: 600;
	}

	.list {
		display: flex;
		flex-direction: column;
		gap: 4px;
		margin: 0;
		padding: 0;
		list-style: none;
	}

	.row {
		display: flex;
		align-items: center;
		gap: 10px;
		min-height: 48px;
		padding: 9px 12px;
		border: 1px solid transparent;
		border-radius: 9px;
		color: inherit;
		text-decoration: none;
	}

	.row:hover {
		background: var(--lacard-hover);
		border-color: var(--lacard-border);
	}

	.done-mark {
		display: grid;
		place-items: center;
		width: 18px;
		height: 18px;
		border: 1px solid var(--lacard-border-strong);
		border-radius: 5px;
		color: #fff;
		flex: none;
	}

	.done-mark.done {
		background: var(--alert-success-color, #36b37e);
		border-color: transparent;
	}

	.title {
		flex: 1;
		min-width: 0;
		font-size: 0.86rem;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}

	.title.done {
		text-decoration: line-through;
		opacity: 0.55;
	}

	.board {
		font-size: 0.72rem;
		opacity: 0.45;
		white-space: nowrap;
	}

	.status {
		font-size: 0.72rem;
		color: var(--lacard-muted);
	}

	.state,
	.empty {
		display: flex;
		flex-direction: column;
		align-items: center;
		justify-content: center;
		gap: 10px;
		padding: 60px 20px;
		border: 1px dashed var(--lacard-border-strong);
		border-radius: 14px;
		text-align: center;
		opacity: 0.7;
	}

	.state {
		flex-direction: row;
		font-size: 0.82rem;
	}

	.empty h2 {
		margin: 0;
		font-size: 1.1rem;
	}

	.empty p {
		margin: 0;
		font-size: 0.82rem;
		opacity: 0.6;
	}

	.error {
		padding: 12px;
		border: 1px solid color-mix(in srgb, var(--alert-error-color, #ff5630) 45%, transparent);
		border-radius: 8px;
		background: color-mix(in srgb, var(--alert-error-color, #ff5630) 9%, transparent);
		font-size: 0.82rem;
	}
</style>
