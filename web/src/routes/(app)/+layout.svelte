<script lang="ts">
	import { goto } from '$app/navigation';
	import { onMount } from 'svelte';
	import type { Snippet } from 'svelte';

	import AppShell from '$lib/components/AppShell.svelte';
	import Spinner from '$lib/components/Spinner.svelte';
	import { startRealtime, stopRealtime } from '$lib/realtime/client';
	import { startUserChannel, stopUserChannel } from '$lib/realtime/user';
	import { boards } from '$lib/stores/boards.svelte';
	import { session } from '$lib/stores/session.svelte';

	let { children }: { children: Snippet } = $props();
	let booted = $state(false);

	onMount(() => {
		void (async () => {
			await session.refresh();
			if (!session.user) {
				await goto('/login');
				return;
			}
			await boards.load();
			startRealtime();
			if (session.user) startUserChannel(session.user.id);
			booted = true;
		})();

		return () => {
			stopUserChannel();
			stopRealtime();
		};
	});
</script>

{#if booted}
	<AppShell>{@render children()}</AppShell>
{:else}
	<div class="boot" role="status">
		<Spinner />
		<span>Loading LaCard…</span>
	</div>
{/if}

<style>
	.boot {
		display: flex;
		flex-direction: column;
		align-items: center;
		justify-content: center;
		gap: 12px;
		min-height: 100dvh;
		font-size: 0.82rem;
		opacity: 0.65;
	}
</style>
