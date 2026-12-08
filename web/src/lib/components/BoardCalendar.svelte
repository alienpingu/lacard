<script lang="ts">
	import { getContext } from 'svelte';

	import type { Card, ColumnView } from '$lib/api/types';
	import type { BoardStore } from '$lib/stores/board.svelte';
	import { dateKey, formatTime } from '$lib/utils/date';
	import { flattenCards } from '$lib/utils/tree';

	import type { CalendarEvent } from '@oicl/openbridge-webcomponents/dist/components/calendar/calendar.js';

	import Icon from './Icon.svelte';
	import ObcCalendar from './openbridge/ObcCalendar.svelte';

	let { columns }: { columns: ColumnView[] } = $props();

	const store = getContext<BoardStore>('board');
	const cards = $derived(flattenCards(columns));

	type DatedCard = {
		card: Card;
		columnTitle: string;
		date: Date;
		kind: 'due' | 'start';
	};

	const dated = $derived<DatedCard[]>(
		cards.flatMap(({ card, columnTitle }) => {
			const iso = card.due_at ?? card.start_at;
			if (!iso) return [];
			const date = new Date(iso);
			if (Number.isNaN(date.getTime())) return [];
			return [
				{ card, columnTitle, date, kind: card.due_at ? ('due' as const) : ('start' as const) }
			];
		})
	);

	const undated = $derived(cards.filter(({ card }) => !card.due_at && !card.start_at).length);

	const events = $derived<CalendarEvent[]>(
		dated.map(({ card, columnTitle, date, kind }) => ({
			date,
			title: card.title,
			description: `${columnTitle} · ${kind === 'due' ? 'Due' : 'Starts'}${card.done ? ' · done' : ''}`,
			startTime: formatTime(date.toISOString()),
			endTime: formatTime(date.toISOString()),
			hasTime: true,
			colorCoded: kind === 'due' && !card.done,
			disabled: card.done
		}))
	);

	let selectedDate = $state(new Date());
	const selectedKey = $derived(dateKey(selectedDate));
	const selectedCards = $derived(dated.filter((item) => dateKey(item.date) === selectedKey));
	const selectedLabel = $derived(
		selectedDate.toLocaleDateString(undefined, {
			weekday: 'long',
			month: 'long',
			day: 'numeric',
			year: 'numeric'
		})
	);

	function selectDate(value: Date): void {
		selectedDate = value;
	}
</script>

<div class="calendar-view">
	<div class="calendar-main">
		<ObcCalendar
			{events}
			{selectedDate}
			date={selectedDate}
			locale={undefined}
			onDateSelect={selectDate}
		/>
	</div>

	<aside class="agenda">
		<div class="agenda-head">
			<div>
				<p class="eyebrow">Selected day</p>
				<h2>{selectedLabel}</h2>
			</div>
			<span class="count">{selectedCards.length}</span>
		</div>

		{#if selectedCards.length === 0}
			<p class="muted">No cards scheduled for this day.</p>
		{:else}
			<ul class="agenda-list">
				{#each selectedCards as item (item.card.id)}
					<li class:done={item.card.done}>
						<span class="kind" class:due={item.kind === 'due'}>
							{item.kind === 'due' ? 'Due' : 'Starts'}
						</span>
						<a href={`/b/${store.boardId}/c/${item.card.id}`}>{item.card.title}</a>
						<time datetime={item.date.toISOString()}>{formatTime(item.date.toISOString())}</time>
						<span class="column">{item.columnTitle}</span>
					</li>
				{/each}
			</ul>
		{/if}

		<p class="footnote">
			<Icon name="calendar" size={13} />
			{dated.length} dated · {undated} without a date
		</p>
	</aside>
</div>

<style>
	.calendar-view {
		display: grid;
		grid-template-columns: minmax(0, 1fr) 300px;
		gap: 16px;
		align-items: start;
	}

	.calendar-main {
		min-width: 0;
		overflow-x: auto;
	}

	.agenda {
		display: flex;
		flex-direction: column;
		min-height: 220px;
		padding: 14px;
		border: 1px solid var(--lacard-border);
		border-radius: 12px;
		background: var(--lacard-surface);
	}

	.agenda-head {
		display: flex;
		align-items: flex-start;
		justify-content: space-between;
		gap: 10px;
		padding-bottom: 10px;
		border-bottom: 1px solid var(--lacard-border);
	}

	.eyebrow {
		margin: 0 0 3px;
		font-size: 0.62rem;
		font-weight: 600;
		letter-spacing: 0.12em;
		text-transform: uppercase;
		opacity: 0.45;
	}

	.agenda h2 {
		margin: 0;
		font-size: 0.92rem;
		letter-spacing: -0.01em;
	}

	.count {
		padding: 1px 7px;
		border-radius: 999px;
		background: var(--lacard-hover);
		font-size: 0.68rem;
		opacity: 0.65;
	}

	.muted {
		margin: 14px 0;
		font-size: 0.78rem;
		opacity: 0.5;
	}

	.agenda-list {
		display: flex;
		flex-direction: column;
		gap: 2px;
		margin: 8px 0;
		padding: 0;
		list-style: none;
	}

	.agenda-list li {
		display: grid;
		grid-template-columns: auto minmax(0, 1fr) auto;
		align-items: center;
		gap: 7px;
		padding: 6px;
		border-radius: 7px;
		font-size: 0.78rem;
	}

	.agenda-list li:hover {
		background: var(--lacard-hover);
	}

	.agenda-list li.done a {
		text-decoration: line-through;
		opacity: 0.5;
	}

	.agenda-list a {
		min-width: 0;
		color: inherit;
		text-decoration: none;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}

	.agenda-list a:hover {
		text-decoration: underline;
	}

	.kind {
		padding: 1px 5px;
		border-radius: 4px;
		background: var(--lacard-hover);
		font-size: 0.6rem;
		font-weight: 600;
		text-transform: uppercase;
		letter-spacing: 0.05em;
		opacity: 0.7;
	}

	.kind.due {
		color: var(--alert-warning-color, #ffab00);
	}

	.agenda-list time {
		font-size: 0.68rem;
		opacity: 0.5;
	}

	.column {
		grid-column: 2 / -1;
		font-size: 0.68rem;
		opacity: 0.45;
	}

	.footnote {
		display: flex;
		align-items: center;
		gap: 5px;
		margin: auto 0 0;
		padding-top: 10px;
		border-top: 1px solid var(--lacard-border);
		font-size: 0.7rem;
		opacity: 0.5;
	}

	@media (max-width: 980px) {
		.calendar-view {
			grid-template-columns: minmax(0, 1fr);
		}

		.agenda {
			min-height: 0;
		}
	}
</style>
