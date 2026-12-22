<script lang="ts">
	import { getContext, tick, untrack } from 'svelte';
	import { dndzone, SOURCES, TRIGGERS, type DndEvent } from 'svelte-dnd-action';

	import type { Card, ColumnView } from '$lib/api/types';
	import { clickOutside } from '$lib/actions/clickOutside';
	import type { BoardStore } from '$lib/stores/board.svelte';
	import { toasts } from '$lib/stores/toast.svelte';
	import { formatEstimate } from '$lib/utils/date';
	import { moveTargetFor, sameCardOrder } from '$lib/utils/dnd';

	import CardTile from './CardTile.svelte';
	import Icon from './Icon.svelte';

	let {
		column,
		dragEnabled = true,
		onMoveCard
	}: {
		column: ColumnView;
		dragEnabled?: boolean;
		onMoveCard: (
			cardId: string,
			columnId: string,
			position: { before_id?: string; after_id?: string }
		) => Promise<void>;
	} = $props();

	const store = getContext<BoardStore>('board');

	let items = $state<Card[]>(untrack(() => column.cards ?? []));
	let adding = $state(false);
	let newTitle = $state('');
	let newInput: HTMLTextAreaElement | undefined = $state();
	let editing = $state(false);
	let draftTitle = $state('');
	let menuOpen = $state(false);
	let menuElement: HTMLDetailsElement | undefined = $state();
	let movingAll = $state(false);
	const otherColumns = $derived((store.columns ?? []).filter((item) => item.id !== column.id));
	const archivedCards = $derived.by(() => {
		if (!store.showArchived) return [];
		return (store.archivedCards ?? []).filter((archive) => {
			if (archive.column_id === column.id) return true;
			if (!archive.parent_id) return false;
			return store.findCard(archive.parent_id)?.column_id === column.id;
		});
	});

	$effect.pre(() => {
		// Filters disable drag-and-drop; do not leave the shared flag stuck if
		// filters change while a drag is in progress.
		if (!dragEnabled) store.dragging = false;

		// Realtime reloads must not reset the list while the user is dragging,
		// or while a cross-column move is still being saved and reloaded.
		if (!store.dragging && !store.moving) items = column.cards ?? [];
	});

	async function startAdd(): Promise<void> {
		adding = true;
		await tick();
		newInput?.focus();
	}

	async function addCard(event?: Event): Promise<void> {
		event?.preventDefault();
		const title = newTitle.trim();
		if (!title) return;
		try {
			await store.createCard(column.id, title);
			newTitle = '';
			await tick();
			newInput?.focus();
		} catch {
			// The store reports the error.
		}
	}

	async function startEdit(): Promise<void> {
		menuOpen = false;
		draftTitle = column.title;
		editing = true;
		await tick();
	}

	async function saveTitle(): Promise<void> {
		if (!editing) return;
		editing = false;
		const title = draftTitle.trim();
		if (!title || title === column.title) {
			draftTitle = column.title;
			return;
		}
		try {
			await store.renameColumn(column.id, title);
		} catch {
			draftTitle = column.title;
		}
	}

	async function moveAllCards(targetColumnId: string): Promise<void> {
		menuOpen = false;
		movingAll = false;
		if (items.length === 0) {
			toasts.push('This column has no cards to move.', 'info');
			return;
		}
		try {
			const count = await store.moveAllCards(column.id, targetColumnId);
			toasts.push(count === 1 ? '1 card moved.' : `${count} cards moved.`, 'success');
		} catch {
			// The store reports the error.
		}
	}

	async function archiveAllCards(): Promise<void> {
		menuOpen = false;
		if (items.length === 0) {
			toasts.push('This column has no cards to archive.', 'info');
			return;
		}
		if (!confirm(`Archive all cards in “${column.title}”? You can restore them later.`)) return;
		try {
			const count = await store.archiveAllCards(column.id);
			toasts.push(count === 1 ? '1 card archived.' : `${count} cards archived.`, 'success');
		} catch {
			// The store reports the error.
		}
	}

	async function deleteAllCards(): Promise<void> {
		menuOpen = false;
		if (items.length === 0) {
			toasts.push('This column has no cards to delete.', 'info');
			return;
		}
		if (!confirm(`Delete all cards in “${column.title}”? This cannot be undone.`)) return;
		try {
			const count = await store.deleteAllCards(column.id);
			toasts.push(count === 1 ? '1 card deleted.' : `${count} cards deleted.`, 'success');
		} catch {
			// The store reports the error.
		}
	}

	async function removeColumn(): Promise<void> {
		menuOpen = false;
		if (!confirm(`Delete the column “${column.title}”? It must be empty.`)) return;
		try {
			await store.deleteColumn(column.id);
		} catch {
			// The store reports the error (for example, a non-empty column).
		}
	}

	function handleConsider(event: CustomEvent<DndEvent<Card>>): void {
		items = event.detail.items;

		const { trigger, id, source } = event.detail.info;
		const containsMoved = items.some((card) => card.id === id);

		if (trigger === TRIGGERS.DRAG_STARTED) {
			store.dragging = true;
			return;
		}

		if (!containsMoved) return;

		store.dragging = true;

		// Keyboard dragging finalizes after every arrow movement. Persist only
		// when the user exits drag mode, not on each intermediate position.
		if (source === SOURCES.KEYBOARD && trigger === TRIGGERS.DRAG_STOPPED) {
			void persist(id);
		}
	}

	function handleFinalize(event: CustomEvent<DndEvent<Card>>): void {
		items = event.detail.items;

		const { trigger, id, source } = event.detail.info;
		const containsMoved = items.some((card) => card.id === id);

		if (trigger === TRIGGERS.DROPPED_OUTSIDE_OF_ANY) {
			store.dragging = false;
			return;
		}

		if (!containsMoved) {
			// This is the source zone for a cross-column move. The destination
			// owns persistence and clears the shared drag state when it is done.
			return;
		}

		if (source === SOURCES.KEYBOARD) {
			// The drag is still active; keep local items frozen until the
			// DRAG_STOPPED consider event tells us the user is done.
			return;
		}

		if (trigger !== TRIGGERS.DROPPED_INTO_ZONE && trigger !== TRIGGERS.DROPPED_INTO_ANOTHER) {
			store.dragging = false;
			return;
		}

		void persist(id);
	}

	function closeMenu(): void {
		if (menuElement) menuElement.open = false;
		menuOpen = false;
		movingAll = false;
	}

	function handleWindowKeydown(event: KeyboardEvent): void {
		if (event.key === 'Escape' && menuOpen) closeMenu();
	}

	async function persist(movedId: string): Promise<void> {
		const target = moveTargetFor(items, movedId);
		if (!target || sameCardOrder(items, column.cards)) {
			store.dragging = false;
			return;
		}

		try {
			await onMoveCard(movedId, column.id, target);
		} finally {
			store.dragging = false;
		}
	}
</script>

{#snippet cardList()}
	{#each items as card (card.id)}
		<CardTile {card} />
	{/each}
{/snippet}

<svelte:window onkeydown={handleWindowKeydown} />

<section class="column" data-column-id={column.id} aria-label={column.title}>
	<header class="column-head">
		{#if editing}
			<form
				class="rename"
				onsubmit={(event) => {
					event.preventDefault();
					void saveTitle();
				}}
			>
				<input
					bind:value={draftTitle}
					maxlength="100"
					aria-label="Column title"
					onblur={() => void saveTitle()}
					onkeydown={(event) => {
						if (event.key === 'Escape') {
							editing = false;
							draftTitle = column.title;
						}
					}}
				/>
			</form>
		{:else}
			<button type="button" class="column-title" title="Rename column" onclick={startEdit}>
				{column.title}
			</button>
		{/if}

		<span class="count">{column.cards?.length ?? 0}</span>

		{#if column.points_cap != null || (column.points_usage ?? 0) > 0}
			<span
				class="column-points"
				class:over={column.points_cap != null && (column.points_usage ?? 0) > column.points_cap}
				title={column.points_cap != null ? 'Active points / column cap' : 'Active points'}
			>
				{formatEstimate(column.points_usage ?? 0)}{#if column.points_cap != null}/{formatEstimate(
						column.points_cap
					)}{/if} pt
			</span>
		{/if}

		<details class="menu" bind:open={menuOpen} use:clickOutside={() => (menuOpen = false)}>
			<summary aria-label="Column actions"><Icon name="more" size={16} /></summary>
			<div class="menu-panel">
				<button type="button" onclick={startEdit}>Rename</button>
				<button
					type="button"
					disabled={items.length === 0}
					onclick={() => (movingAll = !movingAll)}
				>
					Move all cards {movingAll ? '▾' : '▸'}
				</button>
				{#if movingAll}
					<div class="move-all-list" role="group" aria-label="Move all cards to">
						{#each otherColumns as target (target.id)}
							<button type="button" onclick={() => void moveAllCards(target.id)}>
								{target.title}
							</button>
						{:else}
							<span class="move-all-empty">No other columns</span>
						{/each}
					</div>
				{/if}
				<button type="button" disabled={items.length === 0} onclick={() => void archiveAllCards()}>
					Archive all cards
				</button>
				<button
					type="button"
					class="danger"
					disabled={items.length === 0}
					onclick={() => void deleteAllCards()}
				>
					Delete all cards
				</button>
				<button type="button" class="danger" onclick={removeColumn}>Delete</button>
			</div>
		</details>
	</header>

	{#if dragEnabled}
		<section
			class="cards"
			class:empty={items.length === 0}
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
			{@render cardList()}
		</section>
	{:else}
		<section class="cards" class:empty={items.length === 0}>{@render cardList()}</section>
	{/if}

	{#if archivedCards.length > 0}
		<div class="archived-list" aria-label="Archived cards">
			<span class="archived-heading">Archived</span>
			{#each archivedCards as archived (archived.id)}
				<CardTile card={archived} archived />
			{/each}
		</div>
	{/if}

	{#if adding}
		<form class="add-card" onsubmit={addCard}>
			<textarea
				bind:this={newInput}
				bind:value={newTitle}
				placeholder="Card title"
				rows="2"
				maxlength="200"
				onkeydown={(event) => {
					if (event.key === 'Enter' && !event.shiftKey) {
						event.preventDefault();
						void addCard(event);
					}
				}}></textarea>
			<div class="add-actions">
				<button type="submit" class="primary">Add card</button>
				<button
					type="button"
					onclick={() => {
						adding = false;
						newTitle = '';
					}}
				>
					Cancel
				</button>
			</div>
		</form>
	{:else}
		<button type="button" class="add-trigger" onclick={startAdd}>
			<Icon name="plus" size={16} /> Add card
		</button>
	{/if}
</section>

<style>
	.column {
		display: flex;
		flex-direction: column;
		gap: 8px;
		width: 288px;
		min-width: 0;
		min-height: 0;
		max-height: calc(100dvh - var(--lacard-topbar) - 170px);
		padding: 10px;
		border: 1px solid var(--lacard-border);
		border-radius: 12px;
		background: color-mix(in srgb, var(--container-section-color) 52%, transparent);
		flex: none;
	}

	.column-points {
		padding: 2px 5px;
		border-radius: 999px;
		background: var(--lacard-hover);
		font-size: 0.62rem;
		white-space: nowrap;
		opacity: 0.75;
	}

	.column-points.over {
		background: color-mix(in srgb, var(--alert-error-color) 16%, transparent);
		color: var(--alert-error-color);
		opacity: 1;
		font-weight: 600;
	}

	.column-head {
		display: flex;
		align-items: center;
		gap: 8px;
		padding: 2px 2px 4px;
	}

	.column-title {
		flex: 1;
		min-width: 0;
		padding: 4px 5px;
		border: 1px solid transparent;
		border-radius: 6px;
		background: transparent;
		color: inherit;
		font-size: 0.83rem;
		font-weight: 600;
		letter-spacing: 0.01em;
		text-align: left;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}

	.column-title:hover {
		background: var(--lacard-hover);
	}

	.rename {
		flex: 1;
	}

	.rename input {
		width: 100%;
		padding: 4px 7px;
		font-size: 0.83rem;
		font-weight: 600;
	}

	.count {
		min-width: 20px;
		padding: 2px 6px;
		border-radius: 999px;
		background: var(--lacard-hover);
		font-size: 0.68rem;
		text-align: center;
		opacity: 0.65;
	}

	.menu {
		position: relative;
	}

	.menu summary {
		display: grid;
		place-items: center;
		width: 26px;
		height: 26px;
		border-radius: 6px;
		list-style: none;
		cursor: pointer;
		opacity: 0.55;
	}

	.menu summary::-webkit-details-marker {
		display: none;
	}

	.menu summary:hover {
		background: var(--lacard-hover);
		opacity: 1;
	}

	.menu-panel {
		position: absolute;
		top: calc(100% + 4px);
		right: 0;
		z-index: 15;
		min-width: 140px;
		padding: 4px;
		border: 1px solid var(--lacard-border-strong);
		border-radius: 9px;
		background: var(--container-section-color);
		box-shadow: 0 12px 28px color-mix(in srgb, var(--lacard-shadow-color) 28%, transparent);
	}

	.menu-panel button {
		display: block;
		width: 100%;
		padding: 7px 9px;
		border: 0;
		border-radius: 6px;
		background: transparent;
		color: inherit;
		font-size: 0.78rem;
		text-align: left;
	}

	.menu-panel button:hover {
		background: var(--lacard-hover);
	}

	.menu-panel .danger {
		color: var(--alert-error-color);
	}

	.menu-panel button:disabled {
		opacity: 0.4;
		cursor: not-allowed;
	}

	.move-all-list {
		display: flex;
		flex-direction: column;
		gap: 2px;
		margin: 2px 0;
		padding: 4px 4px 4px 10px;
		border-left: 2px solid var(--lacard-border);
	}

	.move-all-list button {
		font-size: 0.74rem;
	}

	.move-all-empty {
		padding: 4px 5px;
		font-size: 0.7rem;
		opacity: 0.5;
	}

	.cards {
		display: flex;
		flex-direction: column;
		gap: 7px;
		flex: 0 1 auto;
		min-height: 48px;
		max-height: 100%;
		min-width: 0;
		overflow-x: hidden;
		overflow-y: auto;
		padding: 1px;
		border-radius: 8px;
		transition:
			background 120ms ease,
			outline-color 120ms ease;
	}

	.cards:global(.dnd-drop-target) {
		outline: 2px dashed var(--border-focus-color);
		outline-offset: -2px;
		background: color-mix(in srgb, var(--element-active-color) 8%, transparent);
	}

	.cards.empty:global(.dnd-drop-target)::after {
		content: 'Drop a card here';
		display: grid;
		place-items: center;
		min-height: 46px;
		color: var(--lacard-muted);
		font-size: 0.75rem;
		pointer-events: none;
	}

	.archived-list {
		display: flex;
		flex-direction: column;
		gap: 7px;
		padding-top: 4px;
		border-top: 1px dashed var(--lacard-border);
	}

	.archived-heading {
		font-size: 0.62rem;
		font-weight: 600;
		letter-spacing: 0.12em;
		text-transform: uppercase;
		opacity: 0.45;
	}

	.add-card {
		display: flex;
		flex-direction: column;
		gap: 6px;
	}

	.add-card textarea {
		width: 100%;
		resize: vertical;
		min-height: 54px;
	}

	.add-actions {
		display: flex;
		gap: 6px;
	}

	.add-actions button {
		min-height: 30px;
		padding: 4px 9px;
		border: 1px solid var(--lacard-border);
		border-radius: 7px;
		background: transparent;
		color: inherit;
		font-size: 0.75rem;
	}

	.add-actions .primary {
		background: var(--element-active-color);
		border-color: transparent;
		color: var(--container-backdrop-color);
	}

	.add-trigger {
		display: flex;
		align-items: center;
		gap: 7px;
		width: 100%;
		padding: 8px;
		border: 1px solid transparent;
		border-radius: 8px;
		background: transparent;
		color: inherit;
		font-size: 0.79rem;
		text-align: left;
		opacity: 0.6;
	}

	.add-trigger:hover {
		background: var(--lacard-hover);
		opacity: 1;
	}

	@media (max-width: 820px) {
		.column {
			max-height: calc(100dvh - var(--lacard-topbar) - 150px);
		}
	}
</style>
