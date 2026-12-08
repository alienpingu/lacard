<script lang="ts">
	import type { Card } from '$lib/api/types';
	import { formatEstimate } from '$lib/utils/date';

	import Icon from './Icon.svelte';

	let { card }: { card: Card } = $props();

	const label = $derived(card.estimate == null ? '' : `${formatEstimate(card.estimate)} pt`);
</script>

{#if card.estimate != null}
	<span class="estimate" title={`Estimate: ${label}`}>
		<Icon name="clock" size={13} />
		{label}
	</span>
{/if}

<style>
	.estimate {
		display: inline-flex;
		align-items: center;
		gap: 4px;
		font-size: 0.75rem;
		font-weight: 500;
		white-space: nowrap;
		color: var(--lacard-muted);
	}
</style>
