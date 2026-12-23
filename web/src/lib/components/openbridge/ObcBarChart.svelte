<script lang="ts">
	import { formatEstimate } from '$lib/utils/date';

	let {
		data,
		unit = 'pt',
		label = 'Bar chart'
	}: {
		data: { label: string; value: number }[];
		unit?: string;
		label?: string;
	} = $props();

	const maxValue = $derived(Math.max(0, ...data.map((item) => item.value)));
	const summary = $derived(
		data.map((item) => `${item.label}: ${formatEstimate(item.value)} ${unit}`).join(', ')
	);

	function barHeight(value: number): string {
		if (maxValue <= 0 || value <= 0) return '0%';
		return `${Math.max(4, (value / maxValue) * 100)}%`;
	}
</script>

<div class="obc-bar-chart" role="list" aria-label={`${label}: ${summary}`}>
	<div class="bars">
		{#each data as item (item.label)}
			<!-- svelte-ignore a11y_no_noninteractive_tabindex -->
			<div
				class="bar-column"
				role="listitem"
				tabindex="0"
				aria-label={`${item.label}: ${formatEstimate(item.value)} ${unit}`}
				title={`${item.label}: ${formatEstimate(item.value)} ${unit}`}
			>
				<span class="bar-value">{formatEstimate(item.value)}</span>
				<div class="bar-track">
					<div class="bar-fill" style={`height:${barHeight(item.value)}`} aria-hidden="true"></div>
					<span class="bar-label">{item.label}</span>
				</div>
			</div>
		{/each}
	</div>
</div>

<style>
	.obc-bar-chart {
		width: 100%;
		min-width: 0;
	}

	.bars {
		display: flex;
		align-items: flex-end;
		gap: 6px;
		min-width: 0;
		overflow-x: auto;
		padding: 4px 2px 8px;
	}

	.bar-column {
		display: flex;
		flex: 0 0 48px;
		flex-direction: column;
		align-items: center;
		gap: 4px;
		width: 48px;
		min-width: 48px;
		max-width: 48px;
		height: 200px;
		cursor: default;
	}

	.bar-value {
		font-size: 0.66rem;
		font-variant-numeric: tabular-nums;
		color: var(--lacard-text);
		opacity: 0.78;
		white-space: nowrap;
	}

	.bar-track {
		position: relative;
		display: flex;
		align-items: flex-end;
		justify-content: center;
		width: 100%;
		flex: 1;
		min-height: 0;
		border-radius: 6px;
		background: color-mix(in srgb, var(--lacard-surface) 62%, transparent);
		border: 1px solid var(--lacard-border);
		overflow: hidden;
	}

	.bar-fill {
		width: 100%;
		min-height: 2px;
		border-radius: 5px 5px 0 0;
		background: var(--lacard-accent);
		transition: height 160ms ease;
	}

	.bar-column:hover .bar-fill,
	.bar-column:focus-visible .bar-fill {
		background: var(--lacard-accent-hover);
	}

	.bar-label {
		position: absolute;
		inset: auto 3px 4px;
		z-index: 1;
		padding: 2px 3px;
		border-radius: 4px;
		background: color-mix(in srgb, var(--lacard-surface) 82%, transparent);
		color: var(--lacard-text);
		font-size: 0.58rem;
		line-height: 1.15;
		text-align: center;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}

	.bar-column:hover .bar-label,
	.bar-column:focus-visible .bar-label {
		background: var(--lacard-surface);
	}

	@media (max-width: 640px) {
		.bar-column {
			height: 170px;
		}
	}
</style>
