<script lang="ts">
	import { getContext } from 'svelte';

	import type { BoardStore } from '$lib/stores/board.svelte';
	import { formatItemTime, type CalendarItem } from '$lib/utils/calendar';

	let {
		item,
		variant = 'chip',
		showTime = true,
		continuesBefore = false,
		continuesAfter = false,
		compact = false
	}: {
		item: CalendarItem;
		variant?: 'chip' | 'bar' | 'timed';
		showTime?: boolean;
		continuesBefore?: boolean;
		continuesAfter?: boolean;
		compact?: boolean;
	} = $props();

	const store = getContext<BoardStore | undefined>('board');
	const href = $derived(`/b/${item.card.board_id || store?.boardId || ''}/c/${item.card.id}`);
	const time = $derived(formatItemTime(item));
	const label = $derived(
		[
			item.card.title,
			time,
			item.columnTitle,
			item.card.done ? 'done' : '',
			item.overdue ? 'overdue' : '',
			item.card.blocked ? 'blocked' : ''
		]
			.filter(Boolean)
			.join(', ')
	);
</script>

<a
	class="event {variant}"
	class:done={item.card.done}
	class:overdue={item.overdue}
	class:compact
	class:continues-before={continuesBefore}
	class:continues-after={continuesAfter}
	style={`--event:${item.color ?? 'var(--border-focus-color)'}`}
	{href}
	title={`${item.card.title} · ${item.columnTitle}`}
	aria-label={label}
>
	{#if variant === 'bar' && continuesBefore}
		<span class="continue" aria-hidden="true">‹</span>
	{/if}
	<span class="title">{item.card.title}</span>
	{#if showTime && time}
		<span class="time">{time}</span>
	{/if}
	{#if variant === 'bar' && continuesAfter}
		<span class="continue end" aria-hidden="true">›</span>
	{/if}
</a>

<style>
	.event {
		display: flex;
		align-items: center;
		gap: 5px;
		min-width: 0;
		border-left: 3px solid var(--event);
		border-radius: 6px;
		background: color-mix(in srgb, var(--event) 13%, transparent);
		color: inherit;
		font-size: 0.72rem;
		line-height: 1.25;
		text-decoration: none;
		overflow: hidden;
		transition:
			background 120ms ease,
			border-color 120ms ease;
	}

	.event:hover,
	.event:focus-visible {
		background: color-mix(in srgb, var(--event) 24%, transparent);
	}

	.event:focus-visible {
		outline: 2px solid var(--border-focus-color);
		outline-offset: 1px;
	}

	.event.chip {
		height: 20px;
		padding: 1px 6px 1px 4px;
	}

	.event.bar {
		height: 20px;
		padding: 1px 6px 1px 4px;
		border-radius: 5px;
	}

	.event.bar.continues-before {
		border-top-left-radius: 0;
		border-bottom-left-radius: 0;
		margin-left: 0;
	}

	.event.bar.continues-after {
		border-top-right-radius: 0;
		border-bottom-right-radius: 0;
	}

	.event.timed {
		flex-direction: column;
		align-items: stretch;
		justify-content: flex-start;
		gap: 1px;
		height: 100%;
		padding: 3px 6px 3px 5px;
		border-left-width: 3px;
		font-size: 0.72rem;
		box-shadow: 0 0 0 1px color-mix(in srgb, var(--container-backdrop-color) 55%, transparent);
	}

	.event.done {
		opacity: 0.52;
	}

	.event.done .title {
		text-decoration: line-through;
	}

	.event.overdue {
		--event: var(--alert-critical-color, #ff5630);
	}

	.title {
		min-width: 0;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}

	.time {
		flex: none;
		font-size: 0.66rem;
		font-variant-numeric: tabular-nums;
		opacity: 0.72;
		white-space: nowrap;
	}

	.event.timed .time {
		font-size: 0.64rem;
	}

	.continue {
		flex: none;
		font-size: 0.75rem;
		line-height: 1;
		opacity: 0.65;
		margin-left: -2px;
	}

	.continue.end {
		margin-left: auto;
		margin-right: -2px;
	}

	.event.compact {
		padding-top: 0;
		padding-bottom: 0;
	}

	.event.compact .time {
		display: none;
	}
</style>
