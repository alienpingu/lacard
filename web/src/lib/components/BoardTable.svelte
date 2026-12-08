<script lang="ts">
	import { goto } from '$app/navigation';
	import { getContext } from 'svelte';

	import type { ColumnView } from '$lib/api/types';
	import type { BoardStore } from '$lib/stores/board.svelte';
	import { formatDueShort, formatEstimate } from '$lib/utils/date';
	import { descendantEstimate, estimateTotal, flattenCards } from '$lib/utils/tree';

	import { CheckboxStatus } from '@oicl/openbridge-webcomponents/dist/components/checkbox/checkbox.js';
	import {
		ObcTableCellType,
		type ObcTableColumn,
		type ObcTableRow
	} from '@oicl/openbridge-webcomponents/dist/components/table/table.js';

	import ObcTable from './openbridge/ObcTable.svelte';

	let { columns }: { columns: ColumnView[] } = $props();

	const store = getContext<BoardStore>('board');
	const cards = $derived(flattenCards(columns));

	const tableColumns: ObcTableColumn[] = [
		{ label: 'Card', key: 'title' },
		{ label: 'Column', key: 'column' },
		{ label: 'Assignee', key: 'assignee' },
		{ label: 'Done', key: 'done' },
		{ label: 'Start', key: 'start' },
		{ label: 'Due', key: 'due' },
		{ label: 'Estimate', key: 'estimate' },
		{ label: 'Total', key: 'rollup' },
		{ label: 'Tags', key: 'tags' },
		{ label: 'Checklist', key: 'checklist' },
		{ label: 'Comments', key: 'comments' }
	];

	const rows = $derived<ObcTableRow[]>(
		cards.map(({ card, depth, columnTitle }) => {
			const checklist = card.checklist ?? [];
			const childPoints = descendantEstimate(card);
			return {
				id: card.id,
				parentId: card.parent_id,
				level: depth,
				expandable: (card.children ?? []).length > 0,
				expanded: true,
				title: { type: ObcTableCellType.Regular, text: card.title, noWrap: false },
				column: { type: ObcTableCellType.Regular, text: columnTitle },
				assignee: {
					type: ObcTableCellType.Regular,
					text: store.member(card.assignee_id)?.display_name ?? '—'
				},
				done: {
					type: ObcTableCellType.Checkbox,
					label: '',
					status: card.done ? CheckboxStatus.checked : CheckboxStatus.unchecked
				},
				start: {
					type: ObcTableCellType.Regular,
					text: card.start_at ? formatDueShort(card.start_at) : '—'
				},
				due: {
					type: ObcTableCellType.Regular,
					text: card.due_at ? formatDueShort(card.due_at) : '—'
				},
				estimate: {
					type: ObcTableCellType.Regular,
					text: card.estimate == null ? '—' : `${formatEstimate(card.estimate)} pt`
				},
				rollup: {
					type: ObcTableCellType.Regular,
					text: childPoints > 0 ? `${formatEstimate(estimateTotal(card))} pt` : '—'
				},
				tags: {
					type: ObcTableCellType.Regular,
					text: (card.tags ?? []).map((tag) => tag.name).join(', ') || '—'
				},
				checklist: {
					type: ObcTableCellType.Regular,
					text:
						checklist.length > 0
							? `${checklist.filter((item) => item.done).length}/${checklist.length}`
							: '—'
				},
				comments: {
					type: ObcTableCellType.Regular,
					text: String(card.comment_count ?? 0)
				}
			};
		})
	);

	function openCard(row: ObcTableRow): void {
		void goto(`/b/${store.boardId}/c/${row.id}`);
	}

	async function toggleDone(rowId: string, done: boolean): Promise<void> {
		try {
			await store.updateCard(rowId, { done });
		} catch {
			// The store reports the error.
		}
	}
</script>

{#if cards.length === 0}
	<div class="empty">
		<h2>No cards in this view</h2>
		<p>Clear filters or add cards from the board view.</p>
	</div>
{:else}
	<div class="table-wrap">
		<ObcTable
			ariaLabel="Board cards"
			{rows}
			columns={tableColumns}
			onRowClick={openCard}
			onToggleDone={toggleDone}
		/>
	</div>
	<p class="hint">Click a row to open the card. Tick the Done cell to complete it.</p>
{/if}

<style>
	.table-wrap {
		overflow-x: auto;
		border: 1px solid var(--lacard-border);
		border-radius: 12px;
		background: var(--lacard-surface);
	}

	.empty {
		max-width: 420px;
		margin: 8vh auto;
		padding: 26px;
		border: 1px solid var(--lacard-border);
		border-radius: 12px;
		text-align: center;
	}

	.empty h2 {
		margin: 0 0 7px;
		font-size: 1.05rem;
	}

	.empty p {
		margin: 0;
		font-size: 0.82rem;
		opacity: 0.55;
	}

	.hint {
		margin: 8px 2px 0;
		font-size: 0.72rem;
		opacity: 0.45;
	}
</style>
