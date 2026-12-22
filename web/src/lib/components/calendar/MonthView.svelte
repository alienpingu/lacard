<script lang="ts">
	import { isSameDay, layoutMonth, weekdayLabels, type CalendarItem } from '$lib/utils/calendar';

	import CalendarEvent from './CalendarEvent.svelte';

	let {
		items,
		anchor,
		now = new Date(),
		onSelectDay
	}: {
		items: CalendarItem[];
		anchor: Date;
		now?: Date;
		onSelectDay: (date: Date) => void;
	} = $props();

	const LANE_HEIGHT = 24;
	const views = $derived(layoutMonth(items, anchor, now));
	const labels = weekdayLabels();
	let openKey = $state<string | null>(null);

	const openDay = $derived(
		openKey === null
			? null
			: (views.flatMap((week) => week.days).find((day) => day.key === openKey) ?? null)
	);

	function togglePopover(event: MouseEvent, key: string): void {
		event.stopPropagation();
		openKey = openKey === key ? null : key;
	}

	$effect(() => {
		if (openKey === null) return;
		const onPointer = (event: PointerEvent) => {
			const target = event.target as HTMLElement | null;
			if (target?.closest('[data-calendar-popover]') || target?.closest('[data-calendar-more]')) {
				return;
			}
			openKey = null;
		};
		const onKeydown = (event: KeyboardEvent) => {
			if (event.key === 'Escape') openKey = null;
		};
		document.addEventListener('pointerdown', onPointer);
		document.addEventListener('keydown', onKeydown);
		return () => {
			document.removeEventListener('pointerdown', onPointer);
			document.removeEventListener('keydown', onKeydown);
		};
	});
</script>

<div class="month" aria-label="Month view">
	<div class="weekdays">
		{#each labels as label (label)}
			<div class="weekday">{label}</div>
		{/each}
	</div>

	{#each views as week (week.start.getTime())}
		<div class="week">
			{#if week.bars.segments.length > 0}
				<div class="bars" style={`height:${week.bars.lanes * LANE_HEIGHT}px`}>
					{#each week.bars.segments as segment (segment.item.card.id)}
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

			<div class="days">
				{#each week.days as day, index (day.key)}
					<div
						class="day"
						class:outside={!day.inMonth}
						class:selected={isSameDay(day.date, anchor)}
						class:today={day.isToday}
						role="group"
						aria-label={`${day.date.toLocaleDateString(undefined, {
							weekday: 'long',
							month: 'long',
							day: 'numeric',
							year: 'numeric'
						})}, ${day.total} ${day.total === 1 ? 'card' : 'cards'}`}
					>
						<div class="day-head">
							<button
								type="button"
								class="day-number"
								class:today={day.isToday}
								onclick={() => onSelectDay(day.date)}
								aria-label={`Open day view for ${day.date.toLocaleDateString(undefined, {
									month: 'long',
									day: 'numeric'
								})}`}
							>
								{day.date.getDate()}
							</button>
							{#if day.total > 0}
								<span class="count" aria-hidden="true">{day.total}</span>
							{/if}
						</div>

						<div class="day-events" style={`padding-top:${week.bars.lanes * LANE_HEIGHT}px`}>
							{#each day.timed as item (item.card.id)}
								<CalendarEvent {item} variant="chip" showTime={false} />
							{/each}
							{#if day.overflow.length > 0}
								<button
									type="button"
									class="more"
									data-calendar-more
									aria-haspopup="dialog"
									aria-expanded={openKey === day.key}
									onclick={(event) => togglePopover(event, day.key)}
								>
									+{day.overflow.length} more
								</button>
							{/if}
						</div>

						{#if openKey === day.key && openDay}
							<div
								class="popover"
								class:right={index >= 5}
								data-calendar-popover
								role="dialog"
								aria-label={`Cards on ${openDay.date.toLocaleDateString(undefined, {
									weekday: 'long',
									month: 'long',
									day: 'numeric'
								})}`}
							>
								<div class="popover-head">
									<strong>
										{openDay.date.toLocaleDateString(undefined, {
											weekday: 'short',
											month: 'short',
											day: 'numeric'
										})}
									</strong>
									<span>{openDay.total}</span>
								</div>
								<ul>
									{#each openDay.all as item (item.card.id)}
										<li>
											<CalendarEvent {item} variant="chip" />
										</li>
									{/each}
								</ul>
							</div>
						{/if}
					</div>
				{/each}
			</div>
		</div>
	{/each}
</div>

<style>
	.month {
		border: 1px solid var(--lacard-border);
		border-radius: 12px;
		background: var(--lacard-surface);
	}

	.weekdays {
		display: grid;
		grid-template-columns: repeat(7, minmax(0, 1fr));
		border-bottom: 1px solid var(--lacard-border);
	}

	.weekday {
		padding: 8px 10px;
		font-size: 0.64rem;
		font-weight: 600;
		letter-spacing: 0.1em;
		text-transform: uppercase;
		opacity: 0.48;
	}

	.week {
		position: relative;
		border-bottom: 1px solid var(--lacard-border);
	}

	.week:last-child {
		border-bottom: 0;
	}

	.days {
		display: grid;
		grid-template-columns: repeat(7, minmax(0, 1fr));
	}

	.day {
		position: relative;
		display: flex;
		flex-direction: column;
		min-height: 118px;
		padding: 5px 6px 8px;
		border-left: 1px solid var(--lacard-border);
		min-width: 0;
	}

	.day:first-child {
		border-left: 0;
	}

	.day.outside {
		opacity: 0.42;
	}

	.day.selected {
		background: color-mix(in srgb, var(--border-focus-color) 6%, transparent);
	}

	.day-head {
		display: flex;
		align-items: center;
		justify-content: space-between;
		height: 24px;
		flex: none;
	}

	.day-number {
		display: inline-grid;
		place-items: center;
		width: 24px;
		height: 24px;
		padding: 0;
		border: 0;
		border-radius: 50%;
		background: transparent;
		color: inherit;
		font-size: 0.74rem;
		font-weight: 600;
		font-variant-numeric: tabular-nums;
	}

	.day-number:hover {
		background: var(--lacard-hover);
	}

	.day-number.today {
		background: var(--border-focus-color);
		color: var(--element-active-inverted-color);
	}

	.day.selected:not(.today) .day-number {
		box-shadow: inset 0 0 0 1px var(--lacard-border-strong);
	}

	.count {
		font-size: 0.62rem;
		font-variant-numeric: tabular-nums;
		opacity: 0.4;
	}

	.day-events {
		display: flex;
		flex-direction: column;
		gap: 2px;
		min-width: 0;
	}

	.more {
		align-self: flex-start;
		padding: 1px 4px;
		border: 0;
		border-radius: 4px;
		background: transparent;
		color: inherit;
		font-size: 0.67rem;
		opacity: 0.62;
	}

	.more:hover,
	.more:focus-visible {
		background: var(--lacard-hover);
		opacity: 1;
	}

	.bars {
		position: absolute;
		top: 29px;
		left: 0;
		right: 0;
		display: grid;
		grid-template-columns: repeat(7, minmax(0, 1fr));
		pointer-events: none;
	}

	.bar-slot {
		grid-row: 1;
		height: 20px;
		min-width: 0;
		padding: 0 1px;
		pointer-events: auto;
	}

	.bar-slot :global(.event) {
		width: 100%;
	}

	.popover {
		position: absolute;
		top: 30px;
		left: 4px;
		z-index: 30;
		display: flex;
		flex-direction: column;
		width: 248px;
		max-height: 300px;
		padding: 8px;
		border: 1px solid var(--lacard-border-strong);
		border-radius: 10px;
		background: var(--container-background-color);
		box-shadow: 0 14px 36px color-mix(in srgb, var(--lacard-shadow-color) 34%, transparent);
		overflow: auto;
	}

	.popover.right {
		left: auto;
		right: 4px;
	}

	.popover-head {
		display: flex;
		align-items: baseline;
		justify-content: space-between;
		gap: 8px;
		padding: 2px 4px 7px;
		border-bottom: 1px solid var(--lacard-border);
		font-size: 0.76rem;
	}

	.popover-head span {
		font-size: 0.66rem;
		opacity: 0.5;
	}

	.popover ul {
		display: flex;
		flex-direction: column;
		gap: 3px;
		margin: 6px 0 0;
		padding: 0;
		list-style: none;
	}

	.popover li {
		display: flex;
	}

	.popover li :global(.event) {
		flex: 1;
		height: 22px;
	}

	@media (max-width: 760px) {
		.day {
			min-height: 96px;
			padding: 4px;
		}

		.weekday {
			padding: 6px;
			text-align: center;
		}

		.count,
		.day-events :global(.event .time) {
			display: none;
		}
	}
</style>
