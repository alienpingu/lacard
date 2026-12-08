<script lang="ts">
	import type { Card } from '$lib/api/types';
	import { formatEstimate } from '$lib/utils/date';
	import { descendantEstimate, estimateTotal } from '$lib/utils/tree';

	import Icon from './Icon.svelte';

	let {
		card,
		showRollup = true
	}: {
		card: Card;
		showRollup?: boolean;
	} = $props();

	const own = $derived(card.estimate);
	const childPoints = $derived(showRollup ? descendantEstimate(card) : 0);
	const total = $derived(showRollup ? estimateTotal(card) : (own ?? 0));
	const title = $derived(
		childPoints > 0
			? `Estimate: ${formatEstimate(total)} pt total (${formatEstimate(own ?? 0)} pt + ${formatEstimate(childPoints)} pt in sub-cards)`
			: `Estimate: ${formatEstimate(total)} pt`
	);
</script>

{#if own != null || childPoints > 0}
	<span class="estimate" {title}>
		<Icon name="clock" size={13} />
		{#if own != null}
			{formatEstimate(own)} pt
		{:else}
			Σ
		{/if}
		{#if childPoints > 0 && own != null}
			<span class="rollup">+ ({formatEstimate(childPoints)})</span>
		{:else if childPoints > 0}
			{formatEstimate(childPoints)} pt
		{/if}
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

	.rollup {
		font-weight: 600;
		color: color-mix(in srgb, currentColor 78%, transparent);
	}
</style>
