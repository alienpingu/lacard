<script lang="ts">
	import type { Card } from '$lib/api/types';

	import Icon from './Icon.svelte';

	let { card, blocker = null }: { card: Card; blocker?: Card | null } = $props();

	const title = $derived(blocker ? `Blocked by ${blocker.title}` : 'Blocked by another card');
</script>

{#if card.blocked}
	<span class="blocked" {title}>
		<Icon name="lock" size={13} />
		Blocked
	</span>
{/if}

<style>
	.blocked {
		display: inline-flex;
		align-items: center;
		gap: 4px;
		font-size: 0.75rem;
		font-weight: 500;
		white-space: nowrap;
		color: var(--alert-warning-color, #ffab00);
	}
</style>
