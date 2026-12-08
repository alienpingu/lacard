<script lang="ts">
	import type { Card } from '$lib/api/types';
	import { formatDue, formatDueShort } from '$lib/utils/date';

	import Icon from './Icon.svelte';

	let { card }: { card: Card } = $props();

	const label = $derived(card.start_at ? formatDueShort(card.start_at) : '');
	const title = $derived(card.start_at ? `Starts ${formatDue(card.start_at)}` : '');
</script>

{#if card.start_at}
	<span class="start" {title}>
		<Icon name="calendar" size={13} />
		{label}
	</span>
{/if}

<style>
	.start {
		display: inline-flex;
		align-items: center;
		gap: 4px;
		font-size: 0.75rem;
		font-weight: 500;
		white-space: nowrap;
		color: var(--lacard-muted);
	}
</style>
