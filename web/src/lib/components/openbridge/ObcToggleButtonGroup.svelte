<script lang="ts">
	import '@oicl/openbridge-webcomponents/dist/components/toggle-button-group/toggle-button-group.js';
	import '@oicl/openbridge-webcomponents/dist/components/toggle-button-option/toggle-button-option.js';

	let {
		options,
		value,
		onSelect,
		label = 'View'
	}: {
		options: { value: string; label: string }[];
		value: string;
		onSelect?: (value: string) => void;
		label?: string;
	} = $props();

	type GroupElement = HTMLElement & { value: string };

	let element: GroupElement | undefined = $state();

	$effect(() => {
		if (element) element.value = value;
	});

	$effect(() => {
		if (!element || !onSelect) return;
		const handler = (event: Event) => {
			const next = (event as CustomEvent<{ value?: string }>).detail?.value;
			if (next) onSelect(next);
		};
		element.addEventListener('change', handler);
		return () => element?.removeEventListener('change', handler);
	});
</script>

<obc-toggle-button-group bind:this={element} hugText aria-label={label}>
	{#each options as option (option.value)}
		<obc-toggle-button-option value={option.value}>{option.label}</obc-toggle-button-option>
	{/each}
</obc-toggle-button-group>
