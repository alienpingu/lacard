<script lang="ts">
	import { onMount, setContext, untrack } from 'svelte';

	import type { Board } from '$lib/api/types';
	import { BoardRealtime } from '$lib/realtime/board';
	import { BoardStore } from '$lib/stores/board.svelte';

	import BoardColumn from './BoardColumn.svelte';
	import CursorLayer from './CursorLayer.svelte';
	import Spinner from './Spinner.svelte';

	let { board, active = false }: { board: Board; active?: boolean } = $props();

	const store = new BoardStore(untrack(() => board.id));
	setContext('board', store);
	let realtime: BoardRealtime | null = null;

	$effect(() => {
		if (board.id) void store.open(board.id);
	});

	onMount(() => {
		try {
			realtime = new BoardRealtime(board.id, store);
			realtime.start();
		} catch (err) {
			// Realtime is an enhancement; the panel can still load its snapshot.
			console.error('space board subscription failed', err);
		}
		return () => {
			realtime?.destroy();
			store.dispose();
		};
	});

	async function handleMove(
		cardId: string,
		columnId: string,
		position: { before_id?: string; after_id?: string }
	): Promise<void> {
		try {
			await store.moveCard(cardId, { column_id: columnId, ...position });
		} catch {
			// The store reports the error and reloads.
		}
	}
</script>

<section class="space-panel" class:active id={`space-panel-${board.id}`} aria-label={board.name}>
	<CursorLayer {store} />
	<header class="panel-head">
		<div>
			<p class="eyebrow">Board</p>
			<h2><a href={`/b/${board.id}`}>{board.name}</a></h2>
		</div>
		<a class="open-link" href={`/b/${board.id}`}>Open</a>
	</header>

	{#if store.loading && !store.snapshot}
		<div class="panel-state"><Spinner /><span>Loading…</span></div>
	{:else if store.error && !store.snapshot}
		<div class="panel-state error" role="alert">{store.error}</div>
	{:else if store.snapshot}
		<div class="panel-board">
			{#if store.columns.length === 0}
				<p class="panel-state">No columns yet.</p>
			{:else}
				{#each store.columns as column (column.id)}
					<BoardColumn {column} dragEnabled={false} onMoveCard={handleMove} />
				{/each}
			{/if}
		</div>
	{/if}
</section>

<style>
	.space-panel {
		position: relative;
		display: flex;
		flex-direction: column;
		gap: 8px;
		min-width: min(420px, 86vw);
		max-width: 560px;
		min-height: 0;
		max-height: calc(100dvh - var(--lacard-topbar) - 150px);
		padding: 12px;
		border: 1px solid var(--lacard-border);
		border-radius: 14px;
		background: color-mix(in srgb, var(--container-section-color) 40%, transparent);
	}

	.space-panel.active {
		border-color: color-mix(in srgb, var(--element-active-color) 45%, var(--lacard-border));
	}

	.panel-head {
		display: flex;
		align-items: flex-end;
		justify-content: space-between;
		gap: 10px;
	}

	.eyebrow {
		margin: 0;
		font-size: 0.62rem;
		font-weight: 600;
		letter-spacing: 0.14em;
		text-transform: uppercase;
		opacity: 0.45;
	}

	h2 {
		margin: 2px 0 0;
		font-size: 1.05rem;
		letter-spacing: -0.02em;
	}

	h2 a {
		color: inherit;
		text-decoration: none;
	}

	.open-link {
		font-size: 0.74rem;
	}

	.panel-board {
		display: flex;
		gap: 8px;
		min-width: 0;
		max-width: 100%;
		max-height: calc(100dvh - var(--lacard-topbar) - 230px);
		overflow: auto;
		padding-bottom: 4px;
	}

	.panel-board :global(.column) {
		width: 240px;
		max-height: calc(100dvh - var(--lacard-topbar) - 270px);
		min-height: 0;
	}

	.panel-state {
		display: flex;
		align-items: center;
		justify-content: center;
		gap: 8px;
		min-height: 120px;
		font-size: 0.78rem;
		opacity: 0.65;
	}

	.panel-state.error {
		opacity: 1;
	}
</style>
