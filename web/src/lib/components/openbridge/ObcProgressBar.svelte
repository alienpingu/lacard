<script lang="ts">
	import '@oicl/openbridge-webcomponents/dist/components/progress-bar/progress-bar.js';

	let {
		value,
		label = ''
	}: {
		value: number;
		label?: string;
	} = $props();

	type ProgressElement = HTMLElement & { value: number; description: string };
	let element: ProgressElement | undefined = $state();

	$effect(() => {
		if (!element) return;
		element.value = value;
		element.description = label;
	});
</script>

<obc-progress-bar
	bind:this={element}
	type="linear"
	mode="determinate"
	showValue
	hasDescription={label !== ''}
	description={label}
></obc-progress-bar>
