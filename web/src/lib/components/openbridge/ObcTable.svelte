<script lang="ts">
	import { CheckboxStatus } from '@oicl/openbridge-webcomponents/dist/components/checkbox/checkbox.js';
	import '@oicl/openbridge-webcomponents/dist/components/table/table.js';
	import type {
		ObcTableCellCheckboxChangeEvent,
		ObcTableColumn,
		ObcTableRow
	} from '@oicl/openbridge-webcomponents/dist/components/table/table.js';

	let {
		rows,
		columns,
		ariaLabel = 'Cards',
		onRowClick,
		onToggleDone
	}: {
		rows: ObcTableRow[];
		columns: ObcTableColumn[];
		ariaLabel?: string;
		onRowClick?: (row: ObcTableRow) => void;
		onToggleDone?: (rowId: string, done: boolean) => void;
	} = $props();

	type TableElement = HTMLElement & {
		data: ObcTableRow[];
		columns: ObcTableColumn[];
	};

	let element: TableElement | undefined = $state();

	$effect(() => {
		if (!element) return;
		element.data = rows;
		element.columns = columns;
	});

	$effect(() => {
		if (!element) return;
		const rowHandler = (event: Event) => {
			const detail = (event as CustomEvent<{ row: ObcTableRow }>).detail;
			if (detail?.row) onRowClick?.(detail.row);
		};
		const checkboxHandler = (event: Event) => {
			const detail = (event as CustomEvent<ObcTableCellCheckboxChangeEvent['detail']>).detail;
			if (!detail) return;
			onToggleDone?.(detail.rowId, detail.status === CheckboxStatus.checked);
		};
		element.addEventListener('row-click', rowHandler);
		element.addEventListener('cell-checkbox-change', checkboxHandler);
		return () => {
			element?.removeEventListener('row-click', rowHandler);
			element?.removeEventListener('cell-checkbox-change', checkboxHandler);
		};
	});
</script>

<obc-table bind:this={element} aria-label={ariaLabel} rowDivider striped></obc-table>
