<script lang="ts">
	import { CheckboxStatus } from '@oicl/openbridge-webcomponents/dist/components/checkbox/checkbox.js';
	import '@oicl/openbridge-webcomponents/dist/components/table/table.js';
	import type {
		ObcTableCellCheckboxChangeEvent,
		ObcTableColumn,
		ObcTableExpandToggleEvent,
		ObcTableRow
	} from '@oicl/openbridge-webcomponents/dist/components/table/table.js';

	let {
		rows,
		columns,
		ariaLabel = 'Cards',
		narrowHeader = false,
		onRowClick,
		onToggleDone,
		onExpandToggle
	}: {
		rows: ObcTableRow[];
		columns: ObcTableColumn[];
		ariaLabel?: string;
		narrowHeader?: boolean;
		onRowClick?: (row: ObcTableRow) => void;
		onToggleDone?: (rowId: string, done: boolean) => void;
		onExpandToggle?: (rowId: string, expanded: boolean) => void;
	} = $props();

	type TableElement = HTMLElement & {
		data: ObcTableRow[];
		columns: ObcTableColumn[];
		narrowHeader: boolean;
		rowDivider: boolean;
		striped: boolean;
	};

	let element: TableElement | undefined = $state();

	$effect(() => {
		if (!element) return;
		element.data = rows;
		element.columns = columns;
		element.narrowHeader = narrowHeader;
		element.rowDivider = true;
		element.striped = true;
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
		const expandHandler = (event: Event) => {
			const detail = (event as CustomEvent<ObcTableExpandToggleEvent['detail']>).detail;
			if (!detail) return;
			onExpandToggle?.(detail.rowId, detail.expanded);
		};
		element.addEventListener('row-click', rowHandler);
		element.addEventListener('cell-checkbox-change', checkboxHandler);
		element.addEventListener('expand-toggle', expandHandler);
		return () => {
			element?.removeEventListener('row-click', rowHandler);
			element?.removeEventListener('cell-checkbox-change', checkboxHandler);
			element?.removeEventListener('expand-toggle', expandHandler);
		};
	});
</script>

<obc-table bind:this={element} aria-label={ariaLabel}></obc-table>
