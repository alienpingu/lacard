<script lang="ts">
	import { getContext } from 'svelte';

	import type { ColumnView } from '$lib/api/types';
	import type { BoardStore } from '$lib/stores/board.svelte';
	import { formatEstimate } from '$lib/utils/date';
	import { chartPalette } from '$lib/utils/palette';
	import {
		boardPointStats,
		boardStats,
		columnPointStats,
		type BoardPointBucket,
		type StatBucket
	} from '$lib/utils/stats';

	import Icon from './Icon.svelte';
	import ObcBarChart from './openbridge/ObcBarChart.svelte';
	import ObcDonutChart from './openbridge/ObcDonutChart.svelte';
	import ObcDualBarChart from './openbridge/ObcDualBarChart.svelte';
	import ObcProgressBar from './openbridge/ObcProgressBar.svelte';

	let {
		columns,
		filtered = false,
		scope = 'board'
	}: {
		columns: ColumnView[];
		filtered?: boolean;
		scope?: 'board' | 'space';
	} = $props();

	const store = getContext<BoardStore>('board');
	const stats = $derived(boardStats(columns, store.members));
	const dimension = $derived(scope === 'space' ? 'board' : 'column');
	const pointsTitle = $derived(scope === 'space' ? 'Points by board' : 'Points by column');
	const emptyPointsLabel = $derived(scope === 'space' ? 'No boards yet.' : 'No columns yet.');
	const points = $derived(scope === 'space' ? boardPointStats(columns) : columnPointStats(columns));
	const chartPoints = $derived.by(() => {
		if (points.length <= 8) return points;
		const ranked = [...points].sort((a, b) => b.total - a.total || a.label.localeCompare(b.label));
		const top = ranked.slice(0, 8);
		const rest = ranked.slice(8);
		return [
			...top,
			{
				key: 'Other',
				label: 'Other',
				total: rest.reduce((sum, item) => sum + item.total, 0),
				completed: rest.reduce((sum, item) => sum + item.completed, 0),
				remaining: rest.reduce((sum, item) => sum + item.remaining, 0)
			}
		];
	});
	const pointsPalette = $derived(chartPalette());
	const pointSlices = $derived(
		chartPoints
			.map((bucket) => ({ label: bucket.label, value: bucket.total }))
			.filter((slice) => slice.value > 0)
			.map((slice, index) => ({
				...slice,
				color:
					slice.label === 'Other'
						? 'var(--lacard-muted)'
						: pointsPalette[index % pointsPalette.length]
			}))
	);
	const pointData = $derived(pointSlices.map(({ label, value }) => ({ label, value })));
	const pointColors = $derived(pointSlices.map((slice) => slice.color));
	const compactDonut = $derived(pointSlices.length > 6);
	const pointsCompletion = $derived(
		stats.estimateTotal > 0 ? (stats.estimateDone / stats.estimateTotal) * 100 : 0
	);

	function pointPercent(bucket: BoardPointBucket): number {
		return bucket.total === 0 ? 0 : (bucket.completed / bucket.total) * 100;
	}

	function percent(bucket: StatBucket): number {
		return bucket.total === 0 ? 0 : (bucket.done / bucket.total) * 100;
	}
</script>

<div class="stats-view">
	{#if filtered}
		<p class="filtered-note">Showing statistics for the filtered card set.</p>
	{/if}

	<section class="kpis" aria-label="Board statistics">
		<div class="kpi">
			<span class="kpi-label">Cards</span>
			<strong>{stats.total}</strong>
			<span class="kpi-sub">{stats.done} done · {stats.open} open</span>
		</div>
		<div class="kpi">
			<span class="kpi-label">Completion</span>
			<strong>{stats.completion.toFixed(0)}%</strong>
			<span class="kpi-sub">{stats.done}/{stats.total} cards</span>
		</div>
		<div class="kpi danger">
			<span class="kpi-label">Overdue</span>
			<strong>{stats.overdue}</strong>
			<span class="kpi-sub">{stats.today} due today · {stats.week} this week</span>
		</div>
		<div class="kpi">
			<span class="kpi-label">Blocked</span>
			<strong>{stats.blocked}</strong>
			<span class="kpi-sub">{stats.unassigned} unassigned</span>
		</div>
		<div class="kpi">
			<span class="kpi-label">Estimate</span>
			<strong>{formatEstimate(stats.estimateTotal)} pt</strong>
			<span class="kpi-sub">
				{formatEstimate(stats.estimateRemaining)} pt remaining · avg
				{formatEstimate(stats.averageEstimate)} pt
			</span>
		</div>
		<div class="kpi">
			<span class="kpi-label">Comments</span>
			<strong>{stats.comments}</strong>
			<span class="kpi-sub">across all cards</span>
		</div>
	</section>

	<section class="panel chart-panel">
		<h2><Icon name="chart" size={15} /> {pointsTitle}</h2>
		{#if points.length === 0}
			<p class="muted">{emptyPointsLabel}</p>
		{:else}
			<ObcBarChart
				data={chartPoints.map((bucket) => ({ label: bucket.label, value: bucket.total }))}
				unit="pt"
				label={pointsTitle}
			/>
		{/if}
	</section>

	<section class="panel chart-panel">
		<h2><Icon name="chart" size={15} /> Completed vs remaining points</h2>
		{#if points.length === 0}
			<p class="muted">{emptyPointsLabel}</p>
		{:else}
			<ObcDualBarChart
				data={chartPoints.map((bucket) => ({
					label: bucket.label,
					completed: bucket.completed,
					remaining: bucket.remaining
				}))}
				unit="pt"
			/>
		{/if}
	</section>

	<section class="panels">
		<div class="panel">
			<h2><Icon name="chart" size={15} /> {pointsTitle}</h2>
			<ObcProgressBar
				value={pointsCompletion}
				label={`${formatEstimate(stats.estimateDone)} of ${formatEstimate(stats.estimateTotal)} points completed`}
			/>
			<div class="chart-wrap">
				{#if pointSlices.length > 0}
					<ObcDonutChart
						data={pointData}
						centerLabel="Points"
						colors={pointColors}
						compact={compactDonut}
					/>
					{#if compactDonut}
						<ul class="donut-legend" aria-label={`Points by ${dimension} legend`}>
							{#each pointSlices as slice (slice.label)}
								<li title={`${slice.label}: ${slice.value} pt`}>
									<span class="legend-dot" style={`--dot:${slice.color}`}></span>
									<span class="legend-label">{slice.label}</span>
									<span class="legend-value">{slice.value}</span>
								</li>
							{/each}
						</ul>
					{/if}
				{:else}
					<p class="muted">No estimated points yet.</p>
				{/if}
			</div>
		</div>

		<div class="panel">
			<h2><Icon name="board" size={15} /> By {dimension}</h2>
			{#if scope === 'space'}
				{#if points.length === 0}
					<p class="muted">No boards yet.</p>
				{:else}
					<ul class="breakdown">
						{#each points as bucket (bucket.key)}
							<li>
								<div class="breakdown-head">
									<span>{bucket.label}</span>
									<span>
										{formatEstimate(bucket.completed)}/{formatEstimate(bucket.total)} pt
									</span>
								</div>
								<div class="bar"><span style={`width:${pointPercent(bucket)}%`}></span></div>
							</li>
						{/each}
					</ul>
				{/if}
			{:else if stats.byColumn.length === 0}
				<p class="muted">No cards yet.</p>
			{:else}
				<ul class="breakdown">
					{#each stats.byColumn as bucket (bucket.key)}
						<li>
							<div class="breakdown-head">
								<span>{bucket.label}</span>
								<span>{bucket.done}/{bucket.total} · {formatEstimate(bucket.estimate)} pt</span>
							</div>
							<div class="bar"><span style={`width:${percent(bucket)}%`}></span></div>
						</li>
					{/each}
				</ul>
			{/if}
		</div>
	</section>

	<section class="panels">
		<div class="panel">
			<h2><Icon name="user" size={15} /> By assignee</h2>
			{#if stats.byAssignee.length === 0}
				<p class="muted">No cards yet.</p>
			{:else}
				<ul class="breakdown">
					{#each stats.byAssignee as bucket (bucket.key)}
						<li>
							<div class="breakdown-head">
								<span>{bucket.label}</span>
								<span>{bucket.total} cards · {formatEstimate(bucket.estimate)} pt</span>
							</div>
							<div class="bar"><span style={`width:${percent(bucket)}%`}></span></div>
						</li>
					{/each}
				</ul>
			{/if}
		</div>

		<div class="panel">
			<h2><Icon name="tag" size={15} /> By tag</h2>
			{#if stats.byTag.length === 0}
				<p class="muted">No tagged cards.</p>
			{:else}
				<ul class="breakdown">
					{#each stats.byTag as bucket (bucket.key)}
						<li>
							<div class="breakdown-head">
								<span>{bucket.label}</span>
								<span>{bucket.total} cards · {formatEstimate(bucket.estimate)} pt</span>
							</div>
							<div class="bar"><span style={`width:${percent(bucket)}%`}></span></div>
						</li>
					{/each}
				</ul>
			{/if}
		</div>
	</section>

	{#if stats.total === 0}
		<div class="empty">
			<h2>No data yet</h2>
			<p>Add cards to the board to see statistics.</p>
		</div>
	{/if}
</div>

<style>
	.stats-view {
		display: flex;
		flex-direction: column;
		gap: 14px;
	}

	.filtered-note {
		margin: 0;
		padding: 7px 10px;
		border: 1px solid var(--lacard-border);
		border-radius: 8px;
		font-size: 0.74rem;
		opacity: 0.65;
	}

	.kpis {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(150px, 1fr));
		gap: 10px;
	}

	.kpi {
		display: flex;
		flex-direction: column;
		gap: 2px;
		padding: 13px 14px;
		border: 1px solid var(--lacard-border);
		border-radius: 11px;
		background: var(--lacard-surface);
	}

	.kpi-label {
		font-size: 0.64rem;
		font-weight: 600;
		letter-spacing: 0.11em;
		text-transform: uppercase;
		opacity: 0.45;
	}

	.kpi strong {
		font-size: 1.5rem;
		letter-spacing: -0.04em;
		line-height: 1.15;
	}

	.kpi-sub {
		font-size: 0.7rem;
		opacity: 0.55;
	}

	.kpi.danger strong {
		color: var(--alert-error-color);
	}

	.panels {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(320px, 1fr));
		gap: 12px;
	}

	.panel {
		padding: 14px;
		border: 1px solid var(--lacard-border);
		border-radius: 12px;
		background: var(--lacard-surface);
	}

	.panel h2 {
		display: inline-flex;
		align-items: center;
		gap: 6px;
		margin: 0 0 12px;
		font-size: 0.8rem;
		font-weight: 600;
		letter-spacing: 0.02em;
	}

	.chart-panel {
		padding: 14px;
		border: 1px solid var(--lacard-border);
		border-radius: 12px;
		background: var(--lacard-surface);
	}

	.chart-wrap {
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 8px;
		min-width: 0;
		margin-top: 8px;
	}

	.donut-legend {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(130px, 1fr));
		gap: 4px 10px;
		width: 100%;
		max-height: 132px;
		margin: 0;
		padding: 0;
		overflow-y: auto;
		list-style: none;
		font-size: 0.7rem;
	}

	.donut-legend li {
		display: grid;
		grid-template-columns: 8px minmax(0, 1fr) auto;
		align-items: center;
		gap: 5px;
		min-width: 0;
	}

	.legend-dot {
		width: 8px;
		height: 8px;
		border-radius: 50%;
		background: var(--dot);
	}

	.legend-label {
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}

	.legend-value {
		font-variant-numeric: tabular-nums;
		opacity: 0.65;
	}

	.breakdown {
		display: flex;
		flex-direction: column;
		gap: 9px;
		max-height: 360px;
		margin: 0;
		padding: 0 2px 0 0;
		overflow-y: auto;
		list-style: none;
	}

	.breakdown-head {
		display: flex;
		align-items: baseline;
		justify-content: space-between;
		gap: 10px;
		min-width: 0;
		margin-bottom: 3px;
		font-size: 0.74rem;
	}

	.breakdown-head span:first-child {
		min-width: 0;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}

	.breakdown-head span:last-child {
		flex: none;
		opacity: 0.5;
		font-size: 0.68rem;
	}

	.bar {
		height: 5px;
		border-radius: 999px;
		background: var(--lacard-hover);
		overflow: hidden;
	}

	.bar span {
		display: block;
		height: 100%;
		border-radius: inherit;
		background: var(--alert-success-color);
	}

	.muted {
		margin: 0;
		font-size: 0.78rem;
		opacity: 0.5;
	}

	.empty {
		padding: 24px;
		border: 1px dashed var(--lacard-border-strong);
		border-radius: 12px;
		text-align: center;
	}

	.empty h2 {
		margin: 0 0 6px;
		font-size: 1rem;
	}

	.empty p {
		margin: 0;
		font-size: 0.8rem;
		opacity: 0.55;
	}
</style>
