<script lang="ts">
	import { clickOutside } from '$lib/actions/clickOutside';
	import type { BoardStore } from '$lib/stores/board.svelte';
	import { toasts } from '$lib/stores/toast.svelte';
	import { formatEstimate } from '$lib/utils/date';

	import Icon from './Icon.svelte';

	let { store }: { store: BoardStore } = $props();

	let open = $state(false);
	let busy = $state(false);
	let pointsCap = $state<string | number>('');
	let mode = $state<'warn' | 'block'>('warn');
	let resetEvery = $state<string | number>('');
	let resetUnit = $state<'day' | 'week' | 'month'>('day');
	let columnDrafts = $state<Record<string, string | number>>({});

	const isOwner = $derived(store.board?.role === 'owner');

	function parseOptionalNumber(
		value: string | number | null | undefined
	): number | null | 'invalid' {
		const trimmed = String(value ?? '').trim();
		if (trimmed === '') return null;
		const parsed = Number(trimmed);
		if (!Number.isFinite(parsed) || parsed < 0) return 'invalid';
		return parsed;
	}

	function syncFromStore(): void {
		pointsCap = store.pointsCap == null ? '' : String(store.pointsCap);
		mode = store.pointsCapMode;
		resetEvery = store.pointsResetEvery == null ? '' : String(store.pointsResetEvery);
		resetUnit = store.pointsResetUnit || 'day';
		columnDrafts = Object.fromEntries(
			store.columns.map((column) => [
				column.id,
				column.points_cap == null ? '' : String(column.points_cap)
			])
		);
	}

	function toggle(): void {
		open = !open;
		if (open) syncFromStore();
	}

	function handleKeydown(event: KeyboardEvent): void {
		if (event.key === 'Escape' && open) open = false;
	}

	async function saveBoard(event: SubmitEvent): Promise<void> {
		event.preventDefault();
		if (busy) return;
		const cap = parseOptionalNumber(pointsCap);
		if (cap === 'invalid') {
			toasts.push('Board point cap must be a non-negative number.', 'error');
			return;
		}
		const every = parseOptionalNumber(resetEvery);
		if (
			every === 'invalid' ||
			(typeof every === 'number' && (!Number.isInteger(every) || every < 1))
		) {
			toasts.push('Reset interval must be a positive whole number or blank for never.', 'error');
			return;
		}
		busy = true;
		try {
			await store.setBoardPointsCap({
				points_cap: cap,
				points_cap_mode: mode,
				points_reset_every: every,
				points_reset_unit: every == null ? '' : resetUnit
			});
			toasts.push('Board point caps saved.', 'success');
			syncFromStore();
		} catch (err) {
			toasts.push(err instanceof Error ? err.message : 'Could not save point caps', 'error');
		} finally {
			busy = false;
		}
	}

	async function saveColumn(columnId: string): Promise<void> {
		if (busy) return;
		const cap = parseOptionalNumber(columnDrafts[columnId] ?? '');
		if (cap === 'invalid') {
			toasts.push('Column point cap must be a non-negative number.', 'error');
			return;
		}
		busy = true;
		try {
			await store.setColumnPointsCap(columnId, cap);
			toasts.push('Column point cap saved.', 'success');
			syncFromStore();
		} catch (err) {
			toasts.push(err instanceof Error ? err.message : 'Could not save column cap', 'error');
		} finally {
			busy = false;
		}
	}
</script>

<svelte:window onkeydown={handleKeydown} />

{#if isOwner}
	<div class="points-caps" use:clickOutside={() => (open = false)}>
		<button
			type="button"
			class="caps-trigger"
			class:over={store.pointsOverCap}
			aria-label="Point caps"
			aria-expanded={open}
			onclick={toggle}
		>
			<Icon name="chart" size={15} /> Caps
			{#if store.pointsCap != null}
				<span class="caps-trigger-usage" class:over={store.pointsOverCap}>
					{formatEstimate(store.pointsUsage)}/{formatEstimate(store.pointsCap)} pt
				</span>
			{/if}
		</button>

		{#if open}
			<div class="caps-panel" role="dialog" aria-label="Point caps">
				<header>
					<div>
						<h2>Agile point caps</h2>
						<p>Active load excludes done cards and Done columns.</p>
					</div>
					<button
						type="button"
						class="icon"
						aria-label="Close point caps"
						onclick={() => (open = false)}
					>
						<Icon name="close" size={14} />
					</button>
				</header>

				<form class="cap-form" onsubmit={saveBoard}>
					<label class="field">
						<span>Board total cap (pt)</span>
						<input
							type="number"
							min="0"
							step="0.5"
							bind:value={pointsCap}
							placeholder="No cap"
							aria-label="Board total points cap"
						/>
					</label>
					<label class="field">
						<span>When exceeded</span>
						<select bind:value={mode} aria-label="Cap enforcement mode">
							<option value="warn">Warn only</option>
							<option value="block">Block changes</option>
						</select>
					</label>
					<div class="reset-row">
						<label class="field">
							<span>Reset every</span>
							<input
								type="number"
								min="1"
								step="1"
								bind:value={resetEvery}
								placeholder="Never"
								aria-label="Reset interval"
							/>
						</label>
						<label class="field">
							<span>Unit</span>
							<select
								bind:value={resetUnit}
								disabled={!String(resetEvery).trim()}
								aria-label="Reset interval unit"
							>
								<option value="day">Days</option>
								<option value="week">Weeks</option>
								<option value="month">Months</option>
							</select>
						</label>
					</div>
					<button type="submit" class="primary" disabled={busy}>Save board caps</button>
					{#if store.pointsResetAt}
						<p class="hint">Next reset: {new Date(store.pointsResetAt).toLocaleString()}</p>
					{/if}
				</form>

				{#if store.columns.length > 0}
					<div class="column-caps">
						<h3>Column caps</h3>
						{#each store.columns as column (column.id)}
							<form
								class="column-row"
								onsubmit={(event) => {
									event.preventDefault();
									void saveColumn(column.id);
								}}
							>
								<span class="column-name" title={column.title}>{column.title}</span>
								<span
									class="column-usage"
									class:over={column.points_cap != null &&
										(column.points_usage ?? 0) > column.points_cap}
								>
									{formatEstimate(column.points_usage ?? 0)} pt
								</span>
								<input
									type="number"
									min="0"
									step="0.5"
									value={columnDrafts[column.id] ?? ''}
									placeholder="No cap"
									aria-label={`${column.title} point cap`}
									oninput={(event) => {
										columnDrafts[column.id] = event.currentTarget.value;
									}}
								/>
								<button type="submit" disabled={busy}>Save</button>
							</form>
						{/each}
					</div>
				{/if}
			</div>
		{/if}
	</div>
{/if}

<style>
	.points-caps {
		position: relative;
		display: inline-flex;
	}

	.caps-trigger {
		display: inline-flex;
		align-items: center;
		gap: 5px;
		min-height: 32px;
		padding: 4px 9px;
		border: 1px solid var(--lacard-border);
		border-radius: 8px;
		background: transparent;
		color: inherit;
		font-size: 0.74rem;
	}

	.caps-trigger:hover,
	.caps-trigger.over {
		background: var(--lacard-hover);
	}

	.caps-trigger.over {
		border-color: var(--alert-error-color);
		color: var(--alert-error-color);
	}

	.caps-trigger-usage {
		font-size: 0.68rem;
		opacity: 0.75;
	}

	.caps-trigger-usage.over {
		color: var(--alert-error-color);
		opacity: 1;
		font-weight: 600;
	}

	.caps-panel {
		position: absolute;
		z-index: 66;
		top: calc(100% + 8px);
		left: 0;
		width: min(340px, 92vw);
		max-height: 70vh;
		overflow-y: auto;
		padding: 12px;
		border: 1px solid var(--lacard-border-strong);
		border-radius: 12px;
		background: var(--container-section-color);
		box-shadow: 0 20px 60px color-mix(in srgb, var(--lacard-shadow-color) 35%, transparent);
	}

	header {
		display: flex;
		align-items: flex-start;
		justify-content: space-between;
		gap: 8px;
		margin-bottom: 8px;
	}

	h2 {
		margin: 0;
		font-size: 0.88rem;
	}

	header p,
	.hint {
		margin: 3px 0 0;
		font-size: 0.68rem;
		line-height: 1.4;
		opacity: 0.55;
	}

	.icon {
		border: 0;
		background: transparent;
		color: inherit;
	}

	.cap-form {
		display: flex;
		flex-direction: column;
		gap: 8px;
	}

	.field {
		display: flex;
		flex-direction: column;
		gap: 4px;
		font-size: 0.72rem;
	}

	.field > span {
		opacity: 0.65;
	}

	.field input,
	.field select,
	.column-row input {
		min-height: 32px;
		padding: 4px 7px;
		font-size: 0.74rem;
	}

	.reset-row {
		display: grid;
		grid-template-columns: minmax(0, 1fr) minmax(0, 1fr);
		gap: 8px;
	}

	.primary,
	.column-row button {
		min-height: 32px;
		padding: 5px 10px;
		border: 1px solid var(--lacard-border);
		border-radius: 8px;
		background: transparent;
		color: inherit;
		font-size: 0.74rem;
	}

	.primary {
		border-color: transparent;
		background: var(--element-active-color);
		color: var(--container-backdrop-color);
		font-weight: 600;
	}

	.column-caps {
		margin-top: 12px;
		padding-top: 10px;
		border-top: 1px solid var(--lacard-border);
	}

	h3 {
		margin: 0 0 6px;
		font-size: 0.68rem;
		letter-spacing: 0.1em;
		text-transform: uppercase;
		opacity: 0.55;
	}

	.column-row {
		display: grid;
		grid-template-columns: minmax(0, 1fr) auto 64px auto;
		align-items: center;
		gap: 5px;
		margin-bottom: 5px;
	}

	.column-name {
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
		font-size: 0.74rem;
	}

	.column-usage {
		font-size: 0.68rem;
		opacity: 0.6;
		white-space: nowrap;
	}

	.column-usage.over {
		color: var(--alert-error-color);
		opacity: 1;
		font-weight: 600;
	}
</style>
