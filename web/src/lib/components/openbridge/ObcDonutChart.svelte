<script lang="ts">
	import '@oicl/openbridge-webcomponents/dist/bars-graphs/donut-chart/donut-chart.js';
	import type { DonutChartDataItem } from '@oicl/openbridge-webcomponents/dist/bars-graphs/donut-chart/donut-chart.js';

	let {
		data,
		centerLabel = 'Total',
		colors
	}: {
		data: DonutChartDataItem[];
		centerLabel?: string;
		colors?: string[];
	} = $props();

	type DonutElement = HTMLElement & {
		data: DonutChartDataItem[];
		colors?: string[];
		centerReadoutLabel: string;
		fixedHeight: number;
	};

	let element: DonutElement | undefined = $state();

	$effect(() => {
		if (!element) return;
		element.data = data;
		if (colors) element.colors = colors;
		element.centerReadoutLabel = centerLabel;
		element.fixedHeight = 260;
	});
</script>

<obc-donut-chart bind:this={element} legend showOuterLabels></obc-donut-chart>
