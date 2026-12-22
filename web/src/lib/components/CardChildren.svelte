<script lang="ts">
	import { getContext } from 'svelte';

	import type { Card } from '$lib/api/types';
	import type { BoardStore } from '$lib/stores/board.svelte';

	import EstimateBadge from './EstimateBadge.svelte';
	import DueBadge from './DueBadge.svelte';
	import Icon from './Icon.svelte';

	let {
		card,
		depth = 0
	}: {
		card: Card;
		depth?: number;
	} = $props();

	const store = getContext<BoardStore>('board');

	type ChildRow = { card: Card; depth: number };

	function flattenChildren(cards: Card[], depth = 0): ChildRow[] {
		const rows: ChildRow[] = [];
		for (const child of cards) {
			rows.push({ card: child, depth });
			rows.push(...flattenChildren(child.children ?? [], depth + 1));
		}
		return rows;
	}

	const rows = $derived(flattenChildren(card.children ?? []));

	async function toggleDone(child: Card, event: MouseEvent): Promise<void> {
		event.preventDefault();
		event.stopPropagation();
		try {
			await store.updateCard(child.id, { done: !child.done });
		} catch {
			// The store reports the error.
		}
	}
</script>

{#if rows.length > 0}
	<ul class="subcards" style={`--depth:${depth}`}>
		{#each rows as row (row.card.id)}
			<li class="subcard" class:done={row.card.done} style={`--row-depth:${row.depth}`}>
				<button
					type="button"
					class="subcheck"
					class:checked={row.card.done}
					aria-label={row.card.done
						? `Mark ${row.card.title} incomplete`
						: `Mark ${row.card.title} complete`}
					onclick={(event) => toggleDone(row.card, event)}
				>
					{#if row.card.done}<Icon name="check" size={10} />{/if}
				</button>
				<a class="subtitle" href={`/b/${store.boardId}/c/${row.card.id}`} title={row.card.title}>
					{row.card.title}
				</a>
				<span class="submeta">
					<DueBadge card={row.card} />
					<EstimateBadge card={row.card} />
					{#if (row.card.children ?? []).length > 0}
						<span class="nested-count" title="Nested sub-cards">
							<Icon name="list" size={11} />
							{row.card.descendant_count ?? (row.card.children ?? []).length}
						</span>
					{/if}
				</span>
			</li>
		{/each}
	</ul>
{/if}

<style>
	.subcards {
		display: flex;
		flex-direction: column;
		gap: 1px;
		margin: 0;
		padding: 0 0 0 calc(10px + var(--depth, 0) * 12px);
		list-style: none;
		border-left: 1px solid var(--lacard-border);
	}

	.subcard {
		display: grid;
		grid-template-columns: 15px minmax(0, 1fr) auto;
		align-items: center;
		gap: 6px;
		padding: 3px 5px 3px calc(5px + var(--row-depth, 0) * 13px);
		border-radius: 5px;
		font-size: 0.76rem;
	}

	.subcard:hover {
		background: var(--lacard-hover);
	}

	.subcheck {
		display: inline-grid;
		place-items: center;
		width: 15px;
		height: 15px;
		padding: 0;
		border: 1px solid var(--lacard-border-strong);
		border-radius: 4px;
		background: transparent;
		color: var(--lacard-on-color);
		flex: none;
	}

	.subcheck.checked {
		background: var(--alert-success-color);
		border-color: transparent;
	}

	.subtitle {
		min-width: 0;
		color: inherit;
		text-decoration: none;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}

	.subtitle:hover {
		text-decoration: underline;
	}

	.subcard.done .subtitle {
		text-decoration: line-through;
		opacity: 0.55;
	}

	.submeta {
		display: inline-flex;
		align-items: center;
		gap: 6px;
		min-width: 0;
	}

	.nested-count {
		display: inline-flex;
		align-items: center;
		gap: 2px;
		font-size: 0.68rem;
		color: var(--lacard-muted);
	}
</style>
