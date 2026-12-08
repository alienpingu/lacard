<script lang="ts">
	import type { Card } from '$lib/api/types';
	import { dueLabel, dueState } from '$lib/utils/date';

	import Icon from './Icon.svelte';

	let { card }: { card: Card } = $props();

	const state = $derived(dueState(card));
	const label = $derived(dueLabel(card));
</script>

{#if state !== 'none' && state !== 'done'}
	<span class="due {state}" title={card.due_at ?? ''}>
		<Icon name="clock" size={13} />
		{label}
	</span>
{/if}

<style>
	.due {
		display: inline-flex;
		align-items: center;
		gap: 4px;
		font-size: 0.75rem;
		font-weight: 500;
		white-space: nowrap;
	}

	.due.overdue {
		color: var(--alert-error-color, #ff5630);
	}

	.due.today {
		color: var(--alert-warning-color, #ffab00);
	}

	.due.upcoming {
		color: var(--lacard-muted);
	}
</style>
