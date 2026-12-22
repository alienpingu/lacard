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
			<div
				class="bar-column"
				role="listitem"
				aria-label={`${item.label}: ${formatEstimate(item.value)} ${unit}`}
				title={`${item.label}: ${formatEstimate(item.value)} ${unit}`}
			>
				<span class="bar-value">{formatEstimate(item.value)}</span>
				<div class="bar-track" aria-hidden="true">
					<div class="bar-fill" style={`height:${barHeight(item.value)}`}></div>
				</div>
				<span class="bar-label">{item.label}</span>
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
		gap: 10px;
		min-width: 0;
		overflow-x: auto;
		padding: 4px 2px 8px;
	}

	.bar-column {
		display: flex;
		flex: 1 0 58px;
		flex-direction: column;
		align-items: center;
		gap: 5px;
		min-width: 58px;
		max-width: 140px;
		height: 190px;
	}

	.bar-value {
		font-size: 0.68rem;
		font-variant-numeric: tabular-nums;
		color: var(--element-active-color);
		opacity: 0.75;
		white-space: nowrap;
	}

	.bar-track {
		display: flex;
		align-items: flex-end;
		justify-content: center;
		width: 100%;
		flex: 1;
		min-height: 0;
		border-radius: 6px;
		background: color-mix(in srgb, var(--container-section-color) 55%, transparent);
		border: 1px solid var(--border-divider-color, var(--lacard-border));
		overflow: hidden;
	}

	.bar-fill {
		width: min(72%, 42px);
		min-height: 2px;
		border-radius: 4px 4px 0 0;
		background: var(--element-active-color);
		transition: height 160ms ease;
	}

	.bar-column:hover .bar-fill,
	.bar-column:focus-within .bar-fill {
		background: var(--element-active-color);
		filter: brightness(1.15);
	}

	.bar-label {
		width: 100%;
		font-size: 0.66rem;
		line-height: 1.2;
		text-align: center;
		color: var(--element-active-color);
		opacity: 0.65;
		overflow: hidden;
		display: -webkit-box;
		line-clamp: 2;
		-webkit-line-clamp: 2;
		-webkit-box-orient: vertical;
		overflow-wrap: anywhere;
	}

	@media (max-width: 640px) {
		.bar-column {
			height: 160px;
		}
	}
</style>
