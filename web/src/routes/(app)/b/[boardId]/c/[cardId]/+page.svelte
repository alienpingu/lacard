<script lang="ts">
	import { page } from '$app/state';

	import BoardView from '$lib/components/BoardView.svelte';
	import CardDrawer from '$lib/components/CardDrawer.svelte';

	const cardId = $derived(page.params.cardId ?? '');
</script>

<BoardView />

{#if cardId}
	<CardDrawer {cardId} />
{/if}
