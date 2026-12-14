<script lang="ts">
	import type { CalendarView } from '$lib/utils/calendar';

	import Icon from '../Icon.svelte';
	import ObcToggleButtonGroup from '../openbridge/ObcToggleButtonGroup.svelte';

	let {
		view,
		label,
		onPrev,
		onNext,
		onToday,
		onViewChange
	}: {
		view: CalendarView;
		label: string;
		onPrev: () => void;
		onNext: () => void;
		onToday: () => void;
		onViewChange: (view: CalendarView) => void;
	} = $props();

	const views = [
		{ value: 'day', label: 'Day' },
		{ value: 'week', label: 'Week' },
		{ value: 'month', label: 'Month' }
	];
</script>

<div class="calendar-toolbar">
	<div class="nav-group">
		<button type="button" class="nav-button" onclick={onToday}>Today</button>
		<div class="stepper">
			<button type="button" class="icon-button" onclick={onPrev} aria-label={`Previous ${view}`}>
				<Icon name="chevronLeft" size={17} />
			</button>
			<button type="button" class="icon-button" onclick={onNext} aria-label={`Next ${view}`}>
				<Icon name="chevronRight" size={17} />
			</button>
		</div>
	</div>

	<h2 class="calendar-title" aria-live="polite">{label}</h2>

	<div class="view-switch">
		<ObcToggleButtonGroup
			options={views}
			value={view}
			onSelect={(next) => onViewChange(next as CalendarView)}
			label="Calendar view"
		/>
	</div>
</div>

<style>
	.calendar-toolbar {
		display: flex;
		align-items: center;
		gap: 10px;
		flex-wrap: wrap;
	}

	.nav-group {
		display: flex;
		align-items: center;
		gap: 8px;
	}

	.stepper {
		display: inline-flex;
		border: 1px solid var(--lacard-border);
		border-radius: 8px;
		overflow: hidden;
	}

	.icon-button {
		display: inline-grid;
		place-items: center;
		width: 32px;
		height: 32px;
		padding: 0;
		border: 0;
		background: transparent;
		color: inherit;
	}

	.icon-button + .icon-button {
		border-left: 1px solid var(--lacard-border);
	}

	.icon-button:hover {
		background: var(--lacard-hover);
	}

	.nav-button {
		height: 32px;
		padding: 0 12px;
		border: 1px solid var(--lacard-border);
		border-radius: 8px;
		background: var(--lacard-surface);
		color: inherit;
		font-size: 0.78rem;
		font-weight: 500;
	}

	.nav-button:hover {
		background: var(--lacard-hover);
	}

	.calendar-title {
		margin: 0;
		min-width: 0;
		font-size: 1rem;
		font-weight: 600;
		letter-spacing: -0.01em;
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
	}

	.view-switch {
		margin-left: auto;
	}

	@media (max-width: 620px) {
		.calendar-title {
			order: 3;
			width: 100%;
		}

		.view-switch {
			margin-left: auto;
		}
	}
</style>
