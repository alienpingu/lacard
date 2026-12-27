<script lang="ts">
	import { formatEstimate } from '$lib/utils/date';

	type DualBar = { label: string; completed: number; remaining: number };

	let {
		data,
		unit = 'pt',
		label = 'Completed vs remaining points'
	}: {
		data: DualBar[];
		unit?: string;
		label?: string;
	} = $props();

	const maxValue = $derived(Math.max(0, ...data.map((item) => item.completed + item.remaining)));

	function height(value: number): string {
		if (maxValue <= 0 || value <= 0) return '0%';
		return `${Math.max(3, (value / maxValue) * 100)}%`;
	}
</script>

<div class="dual-bar-chart" role="list" aria-label={label}>
	<div class="dual-legend" aria-hidden="true">
		<span><i class="dot completed"></i> Completed</span>
		<span><i class="dot remaining"></i> Remaining</span>
	</div>
	<div class="dual-bars">
		{#each data as item (item.label)}
			<!-- svelte-ignore a11y_no_noninteractive_tabindex -->
			<div
				class="dual-column"
				role="listitem"
				tabindex="0"
				title={`${item.label}: ${formatEstimate(item.completed)} ${unit} completed, ${formatEstimate(item.remaining)} ${unit} remaining`}
				aria-label={`${item.label}: ${formatEstimate(item.completed)} ${unit} completed, ${formatEstimate(item.remaining)} ${unit} remaining`}
			>
				<div class="dual-track">
					<div class="dual-fill completed" style={`height:${height(item.completed)}`}></div>
					<div class="dual-fill remaining" style={`height:${height(item.remaining)}`}></div>
					<span class="dual-name">{item.label}</span>
				</div>
			</div>
		{/each}
	</div>
</div>

<style>
	.dual-bar-chart {
		width: 100%;
		min-width: 0;
	}

	.dual-legend {
		display: flex;
		gap: 12px;
		margin-bottom: 6px;
		font-size: 0.68rem;
		opacity: 0.75;
	}

	.dual-legend span {
		display: inline-flex;
		align-items: center;
		gap: 4px;
	}

	.dot {
		width: 8px;
		height: 8px;
		border-radius: 50%;
	}

	.dot.completed {
		background: var(--lacard-accent);
	}

	.dot.remaining {
		background: color-mix(in srgb, var(--lacard-muted) 60%, transparent);
	}

	.dual-bars {
		display: flex;
		align-items: flex-end;
		gap: 8px;
		overflow-x: auto;
		padding: 4px 2px 8px;
	}

	.dual-column {
		display: flex;
		flex: 0 0 54px;
		width: 54px;
		min-width: 54px;
		height: 180px;
	}

	.dual-track {
		position: relative;
		display: flex;
		align-items: flex-end;
		justify-content: center;
		gap: 4px;
		width: 100%;
		border-radius: 6px;
		background: color-mix(in srgb, var(--lacard-surface) 62%, transparent);
		border: 1px solid var(--lacard-border);
		overflow: hidden;
		padding: 0 5px;
	}

	.dual-fill {
		width: 11px;
		min-height: 2px;
		border-radius: 4px 4px 0 0;
		transition: height 160ms ease;
	}

	.dual-fill.completed {
		background: var(--lacard-accent);
	}

	.dual-fill.remaining {
		background: color-mix(in srgb, var(--lacard-muted) 60%, transparent);
	}

	.dual-name {
		position: absolute;
		inset: auto 3px 4px;
		padding: 2px 3px;
		border-radius: 4px;
		background: color-mix(in srgb, var(--lacard-surface) 82%, transparent);
		font-size: 0.58rem;
		text-align: center;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
</style>
