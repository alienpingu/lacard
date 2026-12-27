<script module lang="ts">
	let activeMenuClose: (() => void) | null = null;
</script>

<script lang="ts">
	import { goto } from '$app/navigation';
	import { getContext, tick, untrack } from 'svelte';

	import type { Card } from '$lib/api/types';
	import { clickOutside } from '$lib/actions/clickOutside';
	import type { BoardStore } from '$lib/stores/board.svelte';
	import { toasts } from '$lib/stores/toast.svelte';

	import Avatar from './Avatar.svelte';
	import BlockedBadge from './BlockedBadge.svelte';
	import CardChildren from './CardChildren.svelte';
	import DueBadge from './DueBadge.svelte';
	import EstimateBadge from './EstimateBadge.svelte';
	import Icon from './Icon.svelte';
	import MentionText from './MentionText.svelte';
	import StartBadge from './StartBadge.svelte';

	let { card, archived = false }: { card: Card; archived?: boolean } = $props();

	const store = getContext<BoardStore>('board');
	const tags = $derived(card.tags ?? []);
	const checklist = $derived(card.checklist ?? []);
	const children = $derived(card.children ?? []);
	const checklistDone = $derived(checklist.filter((item) => item.done).length);
	const childrenDone = $derived(children.filter((child) => child.done).length);
	const descendantTotal = $derived(card.descendant_count ?? children.length);
	const assignees = $derived(
		[
			...new Set(
				card.assignee_ids?.length ? card.assignee_ids : card.assignee_id ? [card.assignee_id] : []
			)
		]
			.map((id) => store.member(id))
			.filter((member): member is NonNullable<typeof member> => Boolean(member))
	);
	const blocker = $derived(
		card.blocked_by_card_id ? store.findCard(card.blocked_by_card_id) : null
	);
	const href = $derived(`/b/${store.boardId}/c/${card.id}`);
	const customValues = $derived(
		(store.customFields ?? []).flatMap((field) => {
			const value = card.custom_field_values?.[field.id];
			return value ? [{ label: field.label, value }] : [];
		})
	);
	let touched = false;
	let childrenOpen = $state(untrack(() => !store.subcardsCollapsed));
	let menuOpen = $state(false);
	let menuX = $state(0);
	let menuY = $state(0);
	let menuElement: HTMLDivElement | undefined = $state();
	let triggerElement: HTMLButtonElement | undefined = $state();

	$effect(() => {
		if (!touched) childrenOpen = !store.subcardsCollapsed;
	});

	function closeMenu(restoreFocus = false): void {
		if (!menuOpen) return;
		menuOpen = false;
		if (activeMenuClose === closeMenu) activeMenuClose = null;
		if (restoreFocus) triggerElement?.focus();
	}

	async function openMenuAt(x: number, y: number): Promise<void> {
		activeMenuClose?.();
		activeMenuClose = closeMenu;
		menuX = Math.min(Math.max(8, x), Math.max(8, window.innerWidth - 190));
		menuY = Math.min(Math.max(8, y), Math.max(8, window.innerHeight - 150));
		menuOpen = true;
		await tick();
		if (menuElement) {
			const rect = menuElement.getBoundingClientRect();
			menuX = Math.max(8, Math.min(menuX, window.innerWidth - rect.width - 8));
			menuY = Math.max(8, Math.min(menuY, window.innerHeight - rect.height - 8));
			menuElement.querySelector<HTMLElement>('[role="menuitem"]')?.focus();
		}
	}

	function handleContextMenu(event: MouseEvent): void {
		event.preventDefault();
		void openMenuAt(event.clientX, event.clientY);
	}

	function handleCardKeydown(event: KeyboardEvent): void {
		if (event.key === 'ContextMenu' || (event.shiftKey && event.key === 'F10')) {
			event.preventDefault();
			const rect = (event.currentTarget as HTMLElement).getBoundingClientRect();
			void openMenuAt(rect.left + 12, rect.top + 12);
		}
	}

	async function openMenuFromButton(): Promise<void> {
		if (menuOpen) {
			closeMenu();
			return;
		}
		const rect = triggerElement?.getBoundingClientRect();
		await openMenuAt(rect?.left ?? 8, rect?.bottom ?? 8);
	}

	async function copyCard(): Promise<void> {
		closeMenu();
		try {
			await store.cloneCard(card.id);
			toasts.push('Card copied.', 'success');
		} catch {
			// The store reports the error.
		}
	}

	async function archiveCard(): Promise<void> {
		closeMenu();
		try {
			await store.archiveCard(card.id);
			toasts.push('Card archived.', 'success');
		} catch {
			// The store reports the error.
		}
	}

	async function unarchiveCard(): Promise<void> {
		closeMenu();
		try {
			await store.unarchiveCard(card.id);
			toasts.push('Card restored.', 'success');
		} catch {
			// The store reports the error.
		}
	}

	async function deleteCard(): Promise<void> {
		closeMenu();
		if (!confirm(`Delete the card “${card.title}” and its sub-cards?`)) return;
		try {
			await store.deleteCard(card.id);
			toasts.push('Card deleted.', 'success');
			if (window.location.pathname.endsWith(`/c/${card.id}`)) {
				await goto(`/b/${store.boardId}`);
			}
		} catch {
			// The store reports the error.
		}
	}

	async function shareCard(): Promise<void> {
		closeMenu();
		const url = `${window.location.origin}/b/${store.boardId}/c/${card.id}`;
		try {
			if (!navigator.clipboard?.writeText) throw new Error('Clipboard unavailable');
			await navigator.clipboard.writeText(url);
			toasts.push('Card link copied.', 'success');
		} catch {
			try {
				window.prompt('Copy card link', url);
			} catch {
				// Ignore prompt failures in embedded contexts.
			}
		}
	}

	function handleMenuKeydown(event: KeyboardEvent): void {
		const items = Array.from(menuElement?.querySelectorAll<HTMLElement>('[role="menuitem"]') ?? []);
		if (event.key === 'Escape') {
			event.preventDefault();
			closeMenu(true);
			return;
		}
		if (event.key === 'Tab') {
			closeMenu();
			return;
		}
		if (!['ArrowDown', 'ArrowUp', 'Home', 'End'].includes(event.key)) return;
		event.preventDefault();
		const index = items.indexOf(document.activeElement as HTMLElement);
		let next = 0;
		if (event.key === 'ArrowDown') next = (index + 1) % items.length;
		else if (event.key === 'ArrowUp') next = (index - 1 + items.length) % items.length;
		else if (event.key === 'End') next = items.length - 1;
		items[next]?.focus();
	}

	function toggleChildren(): void {
		touched = true;
		childrenOpen = !childrenOpen;
	}

	async function toggleDone(event: MouseEvent): Promise<void> {
		event.preventDefault();
		event.stopPropagation();
		try {
			await store.updateCard(card.id, { done: !card.done });
		} catch {
			// The store reports the error.
		}
	}
</script>

<!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
<article
	class="card"
	class:done={card.done}
	class:archived
	data-card-id={card.id}
	oncontextmenu={handleContextMenu}
	onkeydown={handleCardKeydown}
>
	<div class="card-top">
		<button
			type="button"
			class="check"
			class:checked={card.done}
			aria-label={card.done ? 'Mark incomplete' : 'Mark complete'}
			onclick={toggleDone}
		>
			{#if card.done}<Icon name="check" size={12} />{/if}
		</button>
		{#if tags.length > 0}
			<div class="tag-dots" aria-label="Tags">
				{#each tags as tag (tag.id)}
					<span class="tag-dot" style={`--tag:${tag.color}`} title={tag.name}></span>
				{/each}
			</div>
		{/if}
		{#if archived}<span class="archived-badge">Archived</span>{/if}
		<div class="grow"></div>
		{#if assignees.length > 0}
			<div class="avatar-stack" aria-label="Assignees">
				{#each assignees.slice(0, 3) as member (member.user_id)}
					<Avatar
						name={member.display_name}
						imageUrl={member.avatar_url ?? ''}
						size={22}
						title={member.email}
					/>
				{/each}
				{#if assignees.length > 3}
					<span class="more-assignees">+{assignees.length - 3}</span>
				{/if}
			</div>
		{/if}
		<button
			bind:this={triggerElement}
			type="button"
			class="card-menu-trigger"
			aria-label={`Actions for ${card.title}`}
			aria-haspopup="menu"
			aria-expanded={menuOpen}
			onclick={(event) => {
				event.preventDefault();
				event.stopPropagation();
				void openMenuFromButton();
			}}
			onpointerdown={(event) => event.stopPropagation()}
		>
			<Icon name="more" size={14} />
		</button>
	</div>

	<div class="card-body">
		<a class="card-title" {href}>
			<h3>{card.title}</h3>
		</a>
		{#if card.description}
			<p class="description"><MentionText text={card.description} /></p>
		{/if}
		<div class="meta">
			<StartBadge {card} />
			<DueBadge {card} />
			<EstimateBadge {card} />
			<BlockedBadge {card} {blocker} />
			{#if checklist.length > 0}
				<span class="metric" title="Checklist progress">
					<Icon name="check" size={13} />
					{checklistDone}/{checklist.length}
				</span>
			{/if}
			{#if children.length > 0}
				<span class="metric" title="Sub-cards">
					<Icon name="list" size={13} />
					{childrenDone}/{children.length}
				</span>
			{/if}
			{#if (card.comment_count ?? 0) > 0}
				<span class="metric" title="Comments">
					<Icon name="comment" size={13} />
					{card.comment_count}
				</span>
			{/if}
		</div>
		{#if customValues.length > 0}
			<div class="custom-values">
				{#each customValues as item (item.label)}
					<span><strong>{item.label}:</strong> {item.value}</span>
				{/each}
			</div>
		{/if}
		{#if archived}
			<div class="archived-actions">
				<button
					type="button"
					class="restore-button"
					onclick={(event) => {
						event.preventDefault();
						event.stopPropagation();
						void unarchiveCard();
					}}
					onpointerdown={(event) => event.stopPropagation()}
				>
					<Icon name="arrowLeft" size={13} /> Restore
				</button>
			</div>
		{/if}
	</div>

	{#if children.length > 0}
		<div class="children-block">
			<button
				type="button"
				class="children-toggle"
				aria-expanded={childrenOpen}
				onclick={toggleChildren}
			>
				<Icon name={childrenOpen ? 'chevron' : 'chevronRight'} size={12} />
				{descendantTotal}
				{descendantTotal === 1 ? 'sub-card' : 'sub-cards'}
			</button>
			{#if childrenOpen}
				<CardChildren {card} />
			{/if}
		</div>
	{/if}

	{#if menuOpen}
		<div
			bind:this={menuElement}
			class="card-context-menu"
			role="menu"
			tabindex="-1"
			aria-label={`Actions for ${card.title}`}
			style={`left:${menuX}px; top:${menuY}px`}
			use:clickOutside={() => closeMenu()}
			oncontextmenu={(event) => {
				event.preventDefault();
				event.stopPropagation();
			}}
			onkeydown={handleMenuKeydown}
			onpointerdown={(event) => event.stopPropagation()}
		>
			<button type="button" role="menuitem" onclick={() => void copyCard()}>
				<Icon name="copy" size={14} /> Copy card
			</button>
			<button type="button" role="menuitem" onclick={() => void shareCard()}>
				<Icon name="share" size={14} /> Share link
			</button>
			{#if archived}
				<button type="button" role="menuitem" onclick={() => void unarchiveCard()}>
					<Icon name="arrowLeft" size={14} /> Restore card
				</button>
			{:else}
				<button type="button" role="menuitem" onclick={() => void archiveCard()}>
					<Icon name="lock" size={14} /> Archive card
				</button>
			{/if}
			<button type="button" role="menuitem" class="danger" onclick={() => void deleteCard()}>
				<Icon name="trash" size={14} /> Delete card
			</button>
		</div>
	{/if}
</article>

<style>
	.avatar-stack {
		display: inline-flex;
		align-items: center;
	}

	.avatar-stack :global(.avatar) {
		margin-left: -6px;
		border: 1px solid var(--lacard-surface);
	}

	.avatar-stack :global(.avatar:first-child) {
		margin-left: 0;
	}

	.more-assignees {
		margin-left: -5px;
		padding: 2px 5px;
		border-radius: 999px;
		background: var(--lacard-hover);
		font-size: 0.62rem;
	}

	.card-menu-trigger {
		display: inline-grid;
		place-items: center;
		width: 22px;
		height: 22px;
		padding: 0;
		border: 0;
		border-radius: 5px;
		background: transparent;
		color: inherit;
		opacity: 0.45;
		flex: none;
	}

	.card-menu-trigger:hover,
	.card-menu-trigger:focus-visible {
		background: var(--lacard-hover);
		opacity: 1;
	}

	.card-context-menu {
		position: fixed;
		z-index: 60;
		display: flex;
		flex-direction: column;
		min-width: 172px;
		padding: 4px;
		border: 1px solid var(--lacard-border-strong);
		border-radius: 9px;
		background: var(--container-section-color);
		box-shadow: 0 12px 28px color-mix(in srgb, var(--lacard-shadow-color) 28%, transparent);
	}

	.card-context-menu button {
		display: flex;
		align-items: center;
		gap: 8px;
		width: 100%;
		padding: 7px 9px;
		border: 0;
		border-radius: 6px;
		background: transparent;
		color: inherit;
		font-size: 0.78rem;
		text-align: left;
	}

	.card-context-menu button:hover,
	.card-context-menu button:focus-visible {
		background: var(--lacard-hover);
		outline: none;
	}

	.card-context-menu .danger {
		color: var(--alert-error-color);
	}

	.card {
		position: relative;
		display: flex;
		flex-direction: column;
		border: 1px solid var(--lacard-border);
		border-radius: 10px;
		background: var(--lacard-surface);
		box-shadow: 0 1px 0 color-mix(in srgb, var(--lacard-text) 2%, transparent) inset;
		transition:
			border-color 120ms ease,
			background 120ms ease,
			transform 120ms ease;
	}

	.card:hover {
		border-color: var(--lacard-border-strong);
		background: color-mix(in srgb, var(--lacard-surface) 78%, currentColor 4%);
	}

	.card.done {
		opacity: 0.72;
	}

	.card-top {
		display: flex;
		align-items: center;
		gap: 7px;
		padding: 8px 10px 0;
	}

	.grow {
		flex: 1;
	}

	.check {
		display: inline-grid;
		place-items: center;
		width: 18px;
		height: 18px;
		padding: 0;
		border: 1px solid var(--lacard-border-strong);
		border-radius: 5px;
		background: transparent;
		color: var(--container-backdrop-color);
		flex: none;
	}

	.check:hover {
		border-color: var(--element-active-color);
	}

	.check.checked {
		background: var(--alert-success-color);
		border-color: transparent;
		color: var(--lacard-on-color);
	}

	.tag-dots {
		display: flex;
		gap: 3px;
	}

	.tag-dot {
		width: 16px;
		height: 5px;
		border-radius: 999px;
		background: var(--tag);
	}

	.card-body {
		position: relative;
		display: flex;
		flex-direction: column;
		gap: 8px;
		padding: 7px 10px 10px;
		color: inherit;
		text-decoration: none;
	}

	.card-title {
		color: inherit;
		text-decoration: none;
	}

	/* Stretched link: the whole body opens the card, except real links inside. */
	.card-title::after {
		content: '';
		position: absolute;
		inset: 0;
	}

	.description :global(.link) {
		position: relative;
		z-index: 1;
	}

	h3 {
		margin: 0;
		font-size: 0.88rem;
		font-weight: 600;
		line-height: 1.35;
		letter-spacing: -0.01em;
		overflow-wrap: anywhere;
	}

	.card.archived {
		border-style: dashed;
		opacity: 0.72;
	}

	.archived-badge {
		padding: 2px 6px;
		border-radius: 999px;
		background: var(--lacard-hover);
		font-size: 0.58rem;
		font-weight: 600;
		letter-spacing: 0.05em;
		text-transform: uppercase;
		opacity: 0.75;
	}

	.archived-actions {
		position: relative;
		z-index: 2;
		display: flex;
	}

	.restore-button {
		display: inline-flex;
		align-items: center;
		gap: 5px;
		min-height: 28px;
		padding: 3px 8px;
		border: 1px solid var(--lacard-border);
		border-radius: 6px;
		background: transparent;
		color: inherit;
		font-size: 0.7rem;
	}

	.restore-button:hover {
		background: var(--lacard-hover);
	}

	.card.done h3 {
		text-decoration: line-through;
		text-decoration-thickness: 1px;
	}

	.description {
		margin: 0;
		font-size: 0.76rem;
		line-height: 1.45;
		opacity: 0.6;
		display: -webkit-box;
		line-clamp: 2;
		-webkit-line-clamp: 2;
		-webkit-box-orient: vertical;
		overflow: hidden;
	}

	.meta {
		display: flex;
		align-items: center;
		flex-wrap: wrap;
		gap: 10px;
		min-height: 17px;
		font-size: 0.72rem;
	}

	.custom-values {
		display: flex;
		flex-wrap: wrap;
		gap: 6px 10px;
		font-size: 0.68rem;
		overflow-wrap: anywhere;
		opacity: 0.65;
	}

	.custom-values strong {
		font-weight: 600;
	}

	.metric {
		display: inline-flex;
		align-items: center;
		gap: 3px;
		color: var(--lacard-muted);
	}

	.card-body:focus-visible {
		outline: 2px solid var(--border-focus-color);
		outline-offset: 2px;
		border-radius: 8px;
	}

	.children-block {
		padding: 0 8px 8px;
	}

	.children-toggle {
		display: inline-flex;
		align-items: center;
		gap: 4px;
		margin: 0 0 4px 2px;
		padding: 2px 5px;
		border: 1px solid transparent;
		border-radius: 5px;
		background: transparent;
		color: var(--lacard-muted);
		font-size: 0.68rem;
		font-weight: 600;
		letter-spacing: 0.02em;
	}

	.children-toggle:hover {
		background: var(--lacard-hover);
		color: inherit;
	}
</style>
