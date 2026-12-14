<script lang="ts">
	import { getContext } from 'svelte';

	import type { ColumnView } from '$lib/api/types';
	import type { BoardStore } from '$lib/stores/board.svelte';
	import {
		addDays,
		addMonths,
		countUndated,
		createCalendarItems,
		formatRangeLabel,
		type CalendarView
	} from '$lib/utils/calendar';

	import Icon from './Icon.svelte';
	import CalendarToolbar from './calendar/CalendarToolbar.svelte';
	import MonthView from './calendar/MonthView.svelte';
	import TimeGridView from './calendar/TimeGridView.svelte';

	let { columns }: { columns: ColumnView[] } = $props();

	const store = getContext<BoardStore>('board');
	const items = $derived(createCalendarItems(columns));
	const undated = $derived(countUndated(columns));
	const view = $derived(store.calendarView);
	const anchor = $derived(store.calendarAnchor);
	const label = $derived(formatRangeLabel(view, anchor));

	function go(direction: -1 | 1): void {
		const current = store.calendarAnchor;
		store.calendarAnchor =
			view === 'month'
				? addMonths(current, direction)
				: view === 'week'
					? addDays(current, 7 * direction)
					: addDays(current, direction);
	}

	function goToday(): void {
		store.calendarAnchor = new Date();
	}

	function setView(next: CalendarView): void {
		store.calendarView = next;
	}

	function selectDay(date: Date): void {
		store.calendarAnchor = date;
		store.calendarView = 'day';
	}
</script>

<section class="calendar-section" aria-label="Board calendar">
	<CalendarToolbar
		{view}
		{label}
		onPrev={() => go(-1)}
		onNext={() => go(1)}
		onToday={goToday}
		onViewChange={setView}
	/>

	<div class="calendar-body">
		{#if view === 'month'}
			<MonthView {items} {anchor} onSelectDay={selectDay} />
		{:else}
			<TimeGridView
				{items}
				{anchor}
				mode={view === 'day' ? 'day' : 'week'}
				onSelectDay={selectDay}
			/>
		{/if}
	</div>

	<p class="calendar-foot">
		<Icon name="calendar" size={13} />
		{items.length} scheduled · {undated} without a date
	</p>
</section>

<style>
	.calendar-section {
		display: flex;
		flex-direction: column;
		gap: 12px;
		min-width: 0;
	}

	.calendar-body {
		min-width: 0;
	}

	.calendar-foot {
		display: flex;
		align-items: center;
		gap: 6px;
		margin: 0;
		font-size: 0.7rem;
		opacity: 0.5;
	}
</style>
