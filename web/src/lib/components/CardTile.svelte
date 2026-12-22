<script lang="ts">
	import { getContext, untrack } from 'svelte';

	import type { Card } from '$lib/api/types';
	import type { BoardStore } from '$lib/stores/board.svelte';

	import Avatar from './Avatar.svelte';
	import BlockedBadge from './BlockedBadge.svelte';
	import CardChildren from './CardChildren.svelte';
	import DueBadge from './DueBadge.svelte';
	import EstimateBadge from './EstimateBadge.svelte';
	import Icon from './Icon.svelte';
	import MentionText from './MentionText.svelte';
	import StartBadge from './StartBadge.svelte';

	let { card }: { card: Card } = $props();

	const store = getContext<BoardStore>('board');
	const tags = $derived(card.tags ?? []);
	const checklist = $derived(card.checklist ?? []);
	const children = $derived(card.children ?? []);
	const checklistDone = $derived(checklist.filter((item) => item.done).length);
	const childrenDone = $derived(children.filter((child) => child.done).length);
	const descendantTotal = $derived(card.descendant_count ?? children.length);
	const assignee = $derived(store.member(card.assignee_id));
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

	$effect(() => {
		if (!touched) childrenOpen = !store.subcardsCollapsed;
	});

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

<article class="card" class:done={card.done} data-card-id={card.id}>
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
		<div class="grow"></div>
		{#if assignee}
			<Avatar
				name={assignee.display_name}
				imageUrl={assignee.avatar_url ?? ''}
				size={22}
				title={assignee.email}
			/>
		{/if}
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
</article>

<style>
	.card {
		position: relative;
		display: flex;
		flex-direction: column;
		border: 1px solid var(--lacard-border);
		border-radius: 10px;
		background: var(--lacard-surface);
		box-shadow: 0 1px 0 rgb(255 255 255 / 2%) inset;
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
		background: var(--alert-success-color, #36b37e);
		border-color: transparent;
		color: #fff;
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
