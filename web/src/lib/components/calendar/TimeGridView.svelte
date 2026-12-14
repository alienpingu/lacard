<script lang="ts">
	import { tick } from 'svelte';

	import {
		addDays,
		dateKey,
		formatHour,
		formatWeekday,
		isSameDay,
		layoutBars,
		layoutDayEvents,
		startOfDay,
		startOfWeek,
		type CalendarItem,
		type TimedEvent
	} from '$lib/utils/calendar';

	import CalendarEvent from './CalendarEvent.svelte';

	let {
		items,
		anchor,
		mode,
		onSelectDay
	}: {
		items: CalendarItem[];
		anchor: Date;
		mode: 'week' | 'day';
		onSelectDay: (date: Date) => void;
	} = $props();

	const HOUR_HEIGHT = 44;
	const LANE_HEIGHT = 24;
	const MIN_HEIGHT_MINUTES = 30;
	const HOURS = Array.from({ length: 24 }, (_, hour) => hour);

	const days = $derived(
		mode === 'week'
			? Array.from({ length: 7 }, (_, index) => addDays(startOfWeek(anchor), index))
			: [startOfDay(anchor)]
	);
	const bars = $derived(layoutBars(items, days[0], days.length, 99));
	const timed = $derived(days.map((day) => layoutDayEvents(items, day)));

	let now = $state(new Date());
	let scroller: HTMLDivElement | undefined = $state();

	$effect(() => {
		const timer = setInterval(() => {
			now = new Date();
		}, 60_000);
		return () => clearInterval(timer);
	});

	const nowTop = $derived(((now.getHours() * 60 + now.getMinutes()) / 60) * HOUR_HEIGHT);

	$effect(() => {
		const range = `${mode}:${dateKey(days[0])}`;
		void range;
		void tick().then(() => {
			if (!scroller) return;
			const hasToday = days.some((day) => isSameDay(day, new Date()));
			const firstHour = hasToday ? Math.max(7, new Date().getHours() - 1) : 8;
			scroller.scrollTop = firstHour * HOUR_HEIGHT;
		});
	});

	function eventHeight(event: TimedEvent): number {
		const minutes = Math.max(MIN_HEIGHT_MINUTES, event.endMin - event.startMin);
		return (minutes / 60) * HOUR_HEIGHT;
	}

	function eventTop(event: TimedEvent): number {
		return (event.startMin / 60) * HOUR_HEIGHT;
	}

	function isWeekend(day: Date): boolean {
		return day.getDay() === 0 || day.getDay() === 6;
	}
</script>

<div class="time-view" style={`--cols:${days.length}; --hour-height:${HOUR_HEIGHT}px`}>
	<div class="day-heads">
		<div class="gutter-head"></div>
		{#each days as day (day.getTime())}
			<button
				type="button"
				class="day-head"
				class:today={isSameDay(day, now)}
				class:weekend={isWeekend(day)}
				onclick={() => onSelectDay(day)}
				aria-label={`Open day view for ${day.toLocaleDateString(undefined, {
					weekday: 'long',
					month: 'long',
					day: 'numeric'
				})}`}
			>
				<span class="weekday">{formatWeekday(day)}</span>
				<span class="date" class:today={isSameDay(day, now)}>{day.getDate()}</span>
			</button>
		{/each}
	</div>

	<div class="all-day">
		<div class="gutter-label">All day</div>
		<div class="all-day-body">
			{#if bars.segments.length === 0}
				<span class="all-day-empty">No all-day cards</span>
			{:else}
				<div class="all-day-bars" style={`height:${bars.lanes * LANE_HEIGHT}px`}>
					{#each bars.segments as segment (segment.item.card.id)}
						<div
							class="bar-slot"
							style={`grid-column:${segment.colStart + 1} / span ${segment.colSpan}; margin-top:${segment.lane * LANE_HEIGHT}px`}
						>
							<CalendarEvent
								item={segment.item}
								variant="bar"
								showTime={false}
								continuesBefore={segment.continuesBefore}
								continuesAfter={segment.continuesAfter}
							/>
						</div>
					{/each}
				</div>
			{/if}
		</div>
	</div>

	<div class="scroll" bind:this={scroller}>
		<div class="grid" style={`height:${24 * HOUR_HEIGHT}px`}>
			<div class="hours" aria-hidden="true">
				{#each HOURS as hour (hour)}
					{#if hour > 0}
						<span class="hour" style={`top:${hour * HOUR_HEIGHT}px`}>{formatHour(hour)}</span>
					{/if}
				{/each}
			</div>

			{#each days as day, index (day.getTime())}
				<div
					class="day-column"
					class:weekend={isWeekend(day)}
					role="group"
					aria-label={`${day.toLocaleDateString(undefined, {
						weekday: 'long',
						month: 'long',
						day: 'numeric'
					})}, ${timed[index].length} timed cards`}
				>
					{#each timed[index] as event (event.item.card.id)}
						{@const height = eventHeight(event)}
						<div
							class="timed-slot"
							style={`top:${eventTop(event)}px; height:${height}px; left:calc(${event.col} / ${event.cols} * 100% + 1px); width:calc(100% / ${event.cols} - 2px);`}
						>
							<CalendarEvent
								item={event.item}
								variant="timed"
								showTime={height >= 34}
								compact={height < 34}
							/>
						</div>
					{/each}

					{#if isSameDay(day, now)}
						<div class="now-line" style={`top:${nowTop}px`} aria-hidden="true">
							<span></span>
						</div>
					{/if}
				</div>
			{/each}
		</div>
	</div>
</div>

<style>
	.time-view {
		display: flex;
		flex-direction: column;
		border: 1px solid var(--lacard-border);
		border-radius: 12px;
		background: var(--lacard-surface);
		overflow: hidden;
	}

	.gutter-head,
	.gutter-label {
		width: 58px;
		flex: none;
	}

	.day-heads {
		display: grid;
		grid-template-columns: 58px repeat(var(--cols), minmax(0, 1fr));
		border-bottom: 1px solid var(--lacard-border);
	}

	.gutter-head {
		border-right: 1px solid var(--lacard-border);
	}

	.day-head {
		display: flex;
		align-items: center;
		justify-content: center;
		gap: 7px;
		min-width: 0;
		padding: 8px 4px;
		border: 0;
		border-left: 1px solid var(--lacard-border);
		background: transparent;
		color: inherit;
	}

	.day-head:hover {
		background: var(--lacard-hover);
	}

	.day-head.weekend {
		background: color-mix(in srgb, currentColor 3%, transparent);
	}

	.weekday {
		font-size: 0.66rem;
		font-weight: 600;
		letter-spacing: 0.08em;
		text-transform: uppercase;
		opacity: 0.5;
	}

	.date {
		display: inline-grid;
		place-items: center;
		min-width: 24px;
		height: 24px;
		border-radius: 50%;
		font-size: 0.78rem;
		font-weight: 600;
		font-variant-numeric: tabular-nums;
	}

	.date.today {
		background: var(--border-focus-color);
		color: var(--element-active-inverted-color);
	}

	.all-day {
		display: flex;
		align-items: stretch;
		border-bottom: 1px solid var(--lacard-border);
		background: color-mix(in srgb, currentColor 2%, transparent);
	}

	.gutter-label {
		display: flex;
		align-items: flex-start;
		justify-content: flex-end;
		padding: 7px 8px 0 0;
		border-right: 1px solid var(--lacard-border);
		font-size: 0.6rem;
		font-weight: 600;
		letter-spacing: 0.08em;
		text-transform: uppercase;
		opacity: 0.42;
	}

	.all-day-body {
		flex: 1;
		min-width: 0;
		max-height: 176px;
		padding: 4px 0;
		overflow-y: auto;
	}

	.all-day-empty {
		display: block;
		padding: 4px 8px;
		font-size: 0.68rem;
		opacity: 0.35;
	}

	.all-day-bars {
		display: grid;
		grid-template-columns: repeat(var(--cols), minmax(0, 1fr));
	}

	.bar-slot {
		grid-row: 1;
		height: 20px;
		min-width: 0;
		padding: 0 1px;
	}

	.bar-slot :global(.event) {
		width: 100%;
	}

	.scroll {
		min-height: 360px;
		max-height: 64vh;
		overflow-y: auto;
	}

	.grid {
		display: grid;
		grid-template-columns: 58px repeat(var(--cols), minmax(0, 1fr));
		position: relative;
	}

	.hours {
		position: relative;
		border-right: 1px solid var(--lacard-border);
	}

	.hour {
		position: absolute;
		right: 8px;
		transform: translateY(-50%);
		font-size: 0.62rem;
		font-variant-numeric: tabular-nums;
		opacity: 0.42;
		white-space: nowrap;
	}

	.day-column {
		position: relative;
		min-width: 0;
		border-left: 1px solid var(--lacard-border);
		background-image:
			repeating-linear-gradient(
				to bottom,
				var(--lacard-border) 0 1px,
				transparent 1px var(--hour-height)
			),
			repeating-linear-gradient(
				to bottom,
				color-mix(in srgb, currentColor 5%, transparent) 0 1px,
				transparent 1px calc(var(--hour-height) / 2)
			);
	}

	.day-column:first-of-type {
		border-left: 0;
	}

	.day-column.weekend {
		background-color: color-mix(in srgb, currentColor 3%, transparent);
	}

	.timed-slot {
		position: absolute;
		z-index: 1;
		min-width: 0;
	}

	.now-line {
		position: absolute;
		left: 0;
		right: 0;
		z-index: 2;
		height: 0;
		border-top: 2px solid var(--alert-critical-color, #ff5630);
		pointer-events: none;
	}

	.now-line span {
		position: absolute;
		top: -5px;
		left: -4px;
		width: 8px;
		height: 8px;
		border-radius: 50%;
		background: var(--alert-critical-color, #ff5630);
	}

	@media (max-width: 760px) {
		.gutter-head,
		.gutter-label,
		.hours {
			width: 44px;
			min-width: 44px;
		}

		.day-heads,
		.grid {
			grid-template-columns: 44px repeat(var(--cols), minmax(84px, 1fr));
		}

		.time-view {
			overflow-x: auto;
		}

		.weekday {
			display: none;
		}
	}
</style>
