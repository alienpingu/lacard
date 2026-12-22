<script lang="ts">
	import { getContext } from 'svelte';

	import type { ColumnView } from '$lib/api/types';
	import type { BoardStore } from '$lib/stores/board.svelte';
	import { formatEstimate } from '$lib/utils/date';
	import { boardStats, columnPointTotals, type StatBucket } from '$lib/utils/stats';

	import Icon from './Icon.svelte';
	import ObcBarChart from './openbridge/ObcBarChart.svelte';
	import ObcDonutChart from './openbridge/ObcDonutChart.svelte';
	import ObcProgressBar from './openbridge/ObcProgressBar.svelte';

	let {
		columns,
		filtered = false
	}: {
		columns: ColumnView[];
		filtered?: boolean;
	} = $props();

	const store = getContext<BoardStore>('board');
	const stats = $derived(boardStats(columns, store.members));
	const columnPalette = [
		'#36b37e',
		'#6554c0',
		'#ffab00',
		'#ff5630',
		'#00a3bf',
		'#c14fa1',
		'#4c9aff',
		'#57d9a3'
	];
	const columnSlices = $derived(
		stats.byColumn
			.map((bucket, index) => ({
				label: bucket.label,
				value: bucket.total,
				color: columnPalette[index % columnPalette.length]
			}))
			.filter((slice) => slice.value > 0)
	);
	const columnData = $derived(columnSlices.map(({ label, value }) => ({ label, value })));
	const columnPoints = $derived(columnPointTotals(columns));
	const columnColors = $derived(columnSlices.map((slice) => slice.color));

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
		<h2><Icon name="chart" size={15} /> Points by column</h2>
		{#if columns.length === 0}
			<p class="muted">No columns yet.</p>
		{:else}
			<ObcBarChart data={columnPoints} unit="pt" label="Points by column" />
		{/if}
	</section>

	<section class="panels">
		<div class="panel">
			<h2><Icon name="chart" size={15} /> Cards by column</h2>
			<ObcProgressBar
				value={stats.completion}
				label={`${stats.done} of ${stats.total} cards done`}
			/>
			<div class="chart-wrap">
				{#if stats.total > 0}
					<ObcDonutChart data={columnData} centerLabel="Cards" colors={columnColors} />
				{:else}
					<p class="muted">No cards in any column.</p>
				{/if}
			</div>
		</div>

		<div class="panel">
			<h2><Icon name="board" size={15} /> By column</h2>
			{#if stats.byColumn.length === 0}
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
		color: var(--alert-error-color, #ff5630);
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
		justify-content: center;
		margin-top: 8px;
	}

	.breakdown {
		display: flex;
		flex-direction: column;
		gap: 9px;
		margin: 0;
		padding: 0;
		list-style: none;
	}

	.breakdown-head {
		display: flex;
		align-items: baseline;
		justify-content: space-between;
		gap: 10px;
		margin-bottom: 3px;
		font-size: 0.74rem;
	}

	.breakdown-head span:last-child {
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
		background: var(--alert-success-color, #36b37e);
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
