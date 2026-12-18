<script lang="ts">
	import { goto } from '$app/navigation';
	import { getContext } from 'svelte';

	import type { ColumnView } from '$lib/api/types';
	import type { BoardStore } from '$lib/stores/board.svelte';
	import { formatDueShort, formatEstimate } from '$lib/utils/date';
	import { descendantEstimate, estimateTotal, flattenCards } from '$lib/utils/tree';

	import { CheckboxStatus } from '@oicl/openbridge-webcomponents/dist/components/checkbox/checkbox.js';
	import { TagColor } from '@oicl/openbridge-webcomponents/dist/components/tag/tag.js';
	import {
		ObcTableCellType,
		type ObcTableCellData,
		type ObcTableColumn,
		type ObcTableRow
	} from '@oicl/openbridge-webcomponents/dist/components/table/table.js';

	import ObcTable from './openbridge/ObcTable.svelte';

	let { columns }: { columns: ColumnView[] } = $props();

	const store = getContext<BoardStore>('board');
	let collapsed = $state<string[]>([]);
	const cards = $derived(flattenCards(columns));
	const visibleCards = $derived.by(() => {
		if (collapsed.length === 0) return cards;
		const parents = new Map(cards.map(({ card }) => [card.id, card.parent_id ?? null]));
		return cards.filter(({ card }) => {
			let parent = card.parent_id ?? null;
			while (parent) {
				if (collapsed.includes(parent)) return false;
				parent = parents.get(parent) ?? null;
			}
			return true;
		});
	});

	function cellText(cell: ObcTableCellData | undefined): string {
		if (!cell) return '';
		if (cell.type === ObcTableCellType.Regular) {
			return typeof cell.text === 'string' ? cell.text : '';
		}
		if (cell.type === ObcTableCellType.Checkbox) {
			return cell.status === CheckboxStatus.checked ? '1' : '0';
		}
		if (cell.type === ObcTableCellType.Tag) {
			return (cell.tags ?? []).map((tag) => tag.label).join(' ');
		}
		return '';
	}

	function compareText(a: ObcTableCellData, b: ObcTableCellData): number {
		return cellText(a).localeCompare(cellText(b), undefined, {
			numeric: true,
			sensitivity: 'base'
		});
	}

	function compareNumber(a: ObcTableCellData, b: ObcTableCellData): number {
		const parse = (cell: ObcTableCellData): number => {
			const match = cellText(cell).match(/-?\d+(?:\.\d+)?/);
			return match ? Number(match[0]) : Number.NEGATIVE_INFINITY;
		};
		return parse(a) - parse(b);
	}

	function sortableColumn(
		label: string,
		key: string,
		compareFunction: (a: ObcTableCellData, b: ObcTableCellData) => number
	): ObcTableColumn {
		return { label, key, sortable: true, compareFunction };
	}

	function tagColor(hex: string | undefined): TagColor {
		if (!hex) return TagColor.gray;
		const value = hex.replace('#', '');
		if (!/^[0-9a-f]{6}$/i.test(value)) return TagColor.gray;
		const r = parseInt(value.slice(0, 2), 16) / 255;
		const g = parseInt(value.slice(2, 4), 16) / 255;
		const b = parseInt(value.slice(4, 6), 16) / 255;
		const max = Math.max(r, g, b);
		const min = Math.min(r, g, b);
		const delta = max - min;
		if (delta < 0.12) return TagColor.gray;
		let hue: number;
		if (max === r) hue = ((g - b) / delta) % 6;
		else if (max === g) hue = (b - r) / delta + 2;
		else hue = (r - g) / delta + 4;
		hue = (hue * 60 + 360) % 360;
		if (hue < 15) return TagColor.red;
		if (hue < 45) return TagColor.orange;
		if (hue < 70) return TagColor.yellow;
		if (hue < 165) return TagColor.green;
		if (hue < 195) return TagColor.teal;
		if (hue < 215) return TagColor.cyan;
		if (hue < 245) return TagColor.blue;
		if (hue < 275) return TagColor.indigo;
		return TagColor.purple;
	}

	const tableColumns: ObcTableColumn[] = [
		sortableColumn('Card', 'title', compareText),
		sortableColumn('Column', 'column', compareText),
		sortableColumn('Assignee', 'assignee', compareText),
		sortableColumn('Done', 'done', compareNumber),
		{ label: 'Start', key: 'start' },
		{ label: 'Due', key: 'due' },
		sortableColumn('Estimate', 'estimate', compareNumber),
		sortableColumn('Total', 'rollup', compareNumber),
		{ label: 'Tags', key: 'tags' },
		sortableColumn('Checklist', 'checklist', compareNumber),
		sortableColumn('Comments', 'comments', compareNumber)
	];

	const rows = $derived<ObcTableRow[]>(
		visibleCards.map(({ card, depth, columnTitle }) => {
			const checklist = card.checklist ?? [];
			const childPoints = descendantEstimate(card);
			return {
				id: card.id,
				parentId: card.parent_id,
				level: depth,
				expandable: (card.children ?? []).length > 0,
				expanded: !collapsed.includes(card.id),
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
					align: 'right',
					text: card.estimate == null ? '—' : `${formatEstimate(card.estimate)} pt`
				},
				rollup: {
					type: ObcTableCellType.Regular,
					align: 'right',
					text: childPoints > 0 ? `${formatEstimate(estimateTotal(card))} pt` : '—'
				},
				tags: {
					type: ObcTableCellType.Tag,
					wrap: true,
					tags: (card.tags ?? []).map((tag) => ({
						id: tag.id,
						label: tag.name,
						color: tagColor(tag.color)
					})),
					label: (card.tags ?? []).map((tag) => tag.name).join(', ') || '—'
				},
				checklist: {
					type: ObcTableCellType.Regular,
					align: 'right',
					text:
						checklist.length > 0
							? `${checklist.filter((item) => item.done).length}/${checklist.length}`
							: '—'
				},
				comments: {
					type: ObcTableCellType.Regular,
					align: 'right',
					text: String(card.comment_count ?? 0)
				}
			};
		})
	);

	const cardById = $derived(new Map(cards.map(({ card }) => [card.id, card])));

	function openCard(row: ObcTableRow): void {
		const card = cardById.get(String(row.id));
		const boardId = card?.board_id || store.boardId;
		void goto(`/b/${boardId}/c/${row.id}`);
	}

	async function toggleDone(rowId: string, done: boolean): Promise<void> {
		try {
			await store.updateCard(rowId, { done });
		} catch {
			// The store reports the error.
		}
	}

	function toggleExpanded(rowId: string, expanded: boolean): void {
		if (expanded) collapsed = collapsed.filter((id) => id !== rowId);
		else if (!collapsed.includes(rowId)) collapsed = [...collapsed, rowId];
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
			narrowHeader
			{rows}
			columns={tableColumns}
			onRowClick={openCard}
			onToggleDone={toggleDone}
			onExpandToggle={toggleExpanded}
		/>
	</div>
	<p class="hint">Click a row to open the card. Tick the Done cell to complete it.</p>
{/if}

<style>
	.table-wrap {
		overflow-x: auto;
		border: 1px solid var(--border-divider-color, var(--lacard-border));
		border-radius: var(--lacard-radius);
		background: var(--container-section-color, var(--lacard-surface));
	}

	.empty {
		max-width: 420px;
		margin: 8vh auto;
		padding: 26px;
		border: 1px solid var(--border-divider-color, var(--lacard-border));
		border-radius: var(--lacard-radius);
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
