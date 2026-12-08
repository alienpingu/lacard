<script lang="ts">
	import '@oicl/openbridge-webcomponents/dist/components/tab-row/tab-row.js';
	import type { TabData } from '@oicl/openbridge-webcomponents/dist/components/tab-row/tab-row.js';

	let {
		tabs,
		selected,
		onSelect
	}: {
		tabs: TabData[];
		selected: string;
		onSelect?: (id: string) => void;
	} = $props();

	let element: HTMLElement | undefined = $state();

	$effect(() => {
		if (!element) return;
		(element as HTMLElement & { tabs: TabData[] }).tabs = tabs;
		(element as HTMLElement & { selectedTabId: string }).selectedTabId = selected;
	});

	$effect(() => {
		if (!element || !onSelect) return;
		const handler = (event: Event) => {
			const detail = (event as CustomEvent<{ id: string }>).detail;
			if (detail?.id) onSelect(detail.id);
		};
		element.addEventListener('tab-selected', handler);
		return () => element?.removeEventListener('tab-selected', handler);
	});
</script>

<obc-tab-row bind:this={element} aria-label="Board views"></obc-tab-row>
