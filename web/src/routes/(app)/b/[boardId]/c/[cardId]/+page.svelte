<script lang="ts">
	import { page } from '$app/state';

	import BoardView from '$lib/components/BoardView.svelte';
	import CardModal from '$lib/components/CardModal.svelte';

	const cardId = $derived(page.params.cardId ?? '');
</script>

<BoardView />

{#if cardId}
	<CardModal {cardId} />
{/if}
