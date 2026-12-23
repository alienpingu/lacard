<script lang="ts">
	import '@oicl/openbridge-webcomponents/dist/bars-graphs/donut-chart/donut-chart.js';
	import type { DonutChartDataItem } from '@oicl/openbridge-webcomponents/dist/bars-graphs/donut-chart/donut-chart.js';

	let {
		data,
		centerLabel = 'Total',
		colors,
		compact = false
	}: {
		data: DonutChartDataItem[];
		centerLabel?: string;
		colors?: string[];
		compact?: boolean;
	} = $props();

	type DonutElement = HTMLElement & {
		data: DonutChartDataItem[];
		colors?: string[];
		centerReadoutLabel: string;
		fixedHeight: number;
		legend: boolean;
		showOuterLabels: boolean;
	};

	let element: DonutElement | undefined = $state();

	$effect(() => {
		if (!element) return;
		element.data = data;
		if (colors) element.colors = colors;
		element.centerReadoutLabel = centerLabel;
		element.fixedHeight = compact ? 210 : 260;
		element.legend = !compact;
		element.showOuterLabels = !compact;
	});
</script>

<obc-donut-chart bind:this={element}></obc-donut-chart>
