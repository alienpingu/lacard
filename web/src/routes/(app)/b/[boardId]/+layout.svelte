<script lang="ts">
	import { page } from '$app/state';
	import { setContext } from 'svelte';
	import type { Snippet } from 'svelte';

	import Icon from '$lib/components/Icon.svelte';
	import Spinner from '$lib/components/Spinner.svelte';
	import { BoardRealtime } from '$lib/realtime/board';
	import { BoardStore } from '$lib/stores/board.svelte';

	let { children }: { children: Snippet } = $props();

	const store = new BoardStore('');
	setContext('board', store);

	const boardId = $derived(page.params.boardId ?? '');

	$effect(() => {
		if (boardId) void store.open(boardId);
	});

	$effect(() => {
		if (!boardId) return;
		let realtime: BoardRealtime;
		try {
			realtime = new BoardRealtime(boardId, store);
			realtime.start();
		} catch (err) {
			// Realtime is an enhancement; a subscription failure must not blank the board.
			console.error('board subscription failed', err);
			return;
		}
		return () => {
			realtime.destroy();
			store.dispose();
		};
	});
</script>

{#if store.loading && !store.snapshot}
	<div class="state" role="status">
		<Spinner />
		<span>Loading board…</span>
	</div>
{:else if store.error && !store.snapshot}
	<div class="state error">
		<Icon name="alert" size={24} />
		<h1>Board unavailable</h1>
		<p>{store.error}</p>
		<div class="actions">
			<button type="button" onclick={() => store.load()}>Retry</button>
			<a href="/boards">Back to boards</a>
		</div>
	</div>
{:else if store.snapshot}
	{@render children()}
{/if}

<style>
	.state {
		display: flex;
		flex-direction: column;
		align-items: center;
		justify-content: center;
		gap: 12px;
		min-height: 60vh;
		padding: 30px;
		text-align: center;
		font-size: 0.84rem;
		opacity: 0.7;
	}

	.state.error {
		opacity: 1;
	}

	.state h1 {
		margin: 6px 0 0;
		font-size: 1.2rem;
		letter-spacing: -0.02em;
	}

	.state p {
		max-width: 44ch;
		margin: 0;
		font-size: 0.82rem;
		opacity: 0.6;
	}

	.state a {
		margin-top: 6px;
		font-size: 0.8rem;
	}

	.actions {
		display: flex;
		align-items: center;
		gap: 12px;
		margin-top: 8px;
	}

	.actions button {
		padding: 6px 14px;
		border: 1px solid var(--lacard-border-strong);
		border-radius: 8px;
		background: transparent;
		color: inherit;
		font-size: 0.8rem;
	}

	.actions a {
		font-size: 0.8rem;
	}
</style>
