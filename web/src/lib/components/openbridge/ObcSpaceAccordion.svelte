<script lang="ts">
	import '@oicl/openbridge-webcomponents/dist/components/accordion-item/accordion-item.js';
	import { untrack, type Snippet } from 'svelte';

	type AccordionElement = HTMLElement & {
		open: boolean;
		title: string;
		disabled: boolean;
	};

	let {
		title,
		open = true,
		children
	}: {
		title: string;
		open?: boolean;
		children: Snippet;
	} = $props();

	let element: AccordionElement | undefined = $state();
	let expanded = $state(untrack(() => open));

	$effect(() => {
		if (!element) return;
		element.title = title;
		element.open = expanded;
	});

	$effect(() => {
		if (!element) return;
		const handler = (event: Event) => {
			const detail = (event as CustomEvent<{ open: boolean }>).detail;
			if (typeof detail?.open === 'boolean') expanded = detail.open;
		};
		element.addEventListener('accordion-item-toggle', handler);
		return () => element?.removeEventListener('accordion-item-toggle', handler);
	});
</script>

<obc-accordion-item bind:this={element} showDivider>
	<div slot="expanded-content" class="accordion-content">
		{@render children()}
	</div>
</obc-accordion-item>

<style>
	:host,
	obc-accordion-item {
		display: block;
		width: 100%;
	}

	.accordion-content {
		display: flex;
		flex-direction: column;
		gap: 2px;
		padding: 4px 0 2px;
	}
</style>
