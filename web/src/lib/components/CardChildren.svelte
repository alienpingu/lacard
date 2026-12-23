<script lang="ts">
	import { getContext, untrack } from 'svelte';
	import { dndzone, SOURCES, TRIGGERS, type DndEvent } from 'svelte-dnd-action';

	import type { Card } from '$lib/api/types';
	import type { BoardStore } from '$lib/stores/board.svelte';
	import { moveTargetFor, sameCardOrder } from '$lib/utils/dnd';

	import EstimateBadge from './EstimateBadge.svelte';
	import CardChildren from './CardChildren.svelte';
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
	let items = $state<Card[]>(untrack(() => card.children ?? []));

	$effect.pre(() => {
		if (!store.dragging && !store.moving) items = card.children ?? [];
	});

	async function toggleDone(child: Card, event: MouseEvent): Promise<void> {
		event.preventDefault();
		event.stopPropagation();
		try {
			await store.updateCard(child.id, { done: !child.done });
		} catch {
			// The store reports the error.
		}
	}

	function handleConsider(event: CustomEvent<DndEvent<Card>>): void {
		items = event.detail.items;
		const { trigger, id, source } = event.detail.info;
		const containsMoved = items.some((item) => item.id === id);
		if (trigger === TRIGGERS.DRAG_STARTED) {
			store.dragging = true;
			return;
		}
		if (!containsMoved) return;
		store.dragging = true;
		if (source === SOURCES.KEYBOARD && trigger === TRIGGERS.DRAG_STOPPED) {
			void persist(id);
		}
	}

	function handleFinalize(event: CustomEvent<DndEvent<Card>>): void {
		items = event.detail.items;
		const { trigger, id, source } = event.detail.info;
		const containsMoved = items.some((item) => item.id === id);
		if (trigger === TRIGGERS.DROPPED_OUTSIDE_OF_ANY) {
			store.dragging = false;
			return;
		}
		if (!containsMoved) return;
		if (source === SOURCES.KEYBOARD) return;
		if (trigger !== TRIGGERS.DROPPED_INTO_ZONE && trigger !== TRIGGERS.DROPPED_INTO_ANOTHER) {
			store.dragging = false;
			return;
		}
		void persist(id);
	}

	async function persist(movedId: string): Promise<void> {
		const target = moveTargetFor(items, movedId);
		if (!target || sameCardOrder(items, card.children)) {
			store.dragging = false;
			return;
		}
		try {
			await store.moveCard(movedId, { parent_id: card.id, ...target });
		} catch {
			// The store reports the error and reloads.
		} finally {
			store.dragging = false;
		}
	}
</script>

{#if items.length > 0}
	<ul
		class="subcards"
		style={`--depth:${depth}`}
		use:dndzone={{
			items,
			type: 'card',
			flipDurationMs: 140,
			dropTargetStyle: {},
			dropTargetClasses: ['dnd-drop-target'],
			delayTouchStart: true,
			centreDraggedOnCursor: true,
			dragDisabled: store.moving
		}}
		onconsider={handleConsider}
		onfinalize={handleFinalize}
	>
		{#each items as child (child.id)}
			<li class="subcard" class:done={child.done}>
				<span class="subdrag" title="Drag to reorder or move" aria-hidden="true">
					<Icon name="drag" size={12} />
				</span>
				<button
					type="button"
					class="subcheck"
					class:checked={child.done}
					aria-label={child.done
						? `Mark ${child.title} incomplete`
						: `Mark ${child.title} complete`}
					onclick={(event) => toggleDone(child, event)}
				>
					{#if child.done}<Icon name="check" size={10} />{/if}
				</button>
				<a class="subtitle" href={`/b/${store.boardId}/c/${child.id}`} title={child.title}>
					{child.title}
				</a>
				<span class="submeta">
					<DueBadge card={child} />
					<EstimateBadge card={child} />
					{#if (child.children ?? []).length > 0}
						<span class="nested-count" title="Nested sub-cards">
							<Icon name="list" size={11} />
							{child.descendant_count ?? (child.children ?? []).length}
						</span>
					{/if}
				</span>
				{#if (child.children ?? []).length > 0}
					<div class="nested-children">
						<CardChildren card={child} depth={depth + 1} />
					</div>
				{/if}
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

	.subcards:global(.dnd-drop-target) {
		outline: 2px dashed var(--border-focus-color);
		outline-offset: -2px;
		background: color-mix(in srgb, var(--element-active-color) 8%, transparent);
	}

	.subcard {
		display: grid;
		grid-template-columns: 18px 15px minmax(0, 1fr) auto;
		align-items: center;
		gap: 5px;
		padding: 3px 5px;
		border-radius: 5px;
		font-size: 0.76rem;
	}

	.subcard:hover {
		background: var(--lacard-hover);
	}

	.subdrag {
		display: inline-grid;
		place-items: center;
		width: 18px;
		height: 18px;
		padding: 0;
		border: 0;
		border-radius: 4px;
		background: transparent;
		color: var(--lacard-muted);
		cursor: grab;
		opacity: 0.55;
	}

	.subdrag:hover,
	.subdrag:focus-visible {
		background: var(--lacard-hover);
		color: var(--lacard-text);
		opacity: 1;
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

	.nested-children {
		grid-column: 1 / -1;
		min-width: 0;
	}
</style>
