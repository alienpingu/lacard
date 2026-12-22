<script lang="ts">
	import { onMount } from 'svelte';

	import type { BoardStore } from '$lib/stores/board.svelte';
	import { cursorSettings } from '$lib/stores/cursorSettings.svelte';
	import { session } from '$lib/stores/session.svelte';
	import { CURSOR_PALETTE } from '$lib/utils/palette';

	let { store }: { store: BoardStore } = $props();

	let layer: HTMLDivElement | undefined = $state();
	let now = $state(Date.now());
	let lastSent = 0;
	let hidden = false;

	const colors = CURSOR_PALETTE;

	const visible = $derived(
		cursorSettings.receive
			? Object.values(store.cursors).filter(
					(cursor) =>
						cursor.user_id !== session.user?.id &&
						now - cursor.ts < 5000 &&
						Number.isFinite(cursor.x) &&
						Number.isFinite(cursor.y)
				)
			: []
	);

	function colorFor(id: string): string {
		let hash = 0;
		for (let i = 0; i < id.length; i += 1) hash = (hash * 31 + id.charCodeAt(i)) | 0;
		return colors[Math.abs(hash) % colors.length];
	}

	function handlePointer(event: PointerEvent): void {
		if (hidden || !cursorSettings.send || !layer || !store.boardId) return;
		const timestamp = Date.now();
		if (timestamp - lastSent < 100) return;
		const rect = layer.getBoundingClientRect();
		if (rect.width === 0 || rect.height === 0) return;
		// In space mode several CursorLayers listen on the window. Only the
		// panel under the pointer may publish, and coordinates stay local to it.
		const insideX = event.clientX >= rect.left && event.clientX <= rect.right;
		const insideY = event.clientY >= rect.top && event.clientY <= rect.bottom;
		if (!insideX || !insideY) return;
		const x = Math.min(1, Math.max(0, (event.clientX - rect.left) / rect.width));
		const y = Math.min(1, Math.max(0, (event.clientY - rect.top) / rect.height));
		lastSent = timestamp;
		store.sendCursor(Number(x.toFixed(4)), Number(y.toFixed(4)));
	}

	function clearLocal(): void {
		store.cursors = {};
	}

	onMount(() => {
		cursorSettings.load();
		const ticker = window.setInterval(() => (now = Date.now()), 1000);
		function visibility(): void {
			hidden = document.visibilityState === 'hidden';
			if (hidden) clearLocal();
		}
		document.addEventListener('visibilitychange', visibility);
		window.addEventListener('pointermove', handlePointer, { passive: true });
		return () => {
			window.clearInterval(ticker);
			document.removeEventListener('visibilitychange', visibility);
			window.removeEventListener('pointermove', handlePointer);
			clearLocal();
		};
	});
</script>

<div class="cursor-layer" bind:this={layer} data-board-id={store.boardId} aria-hidden="true">
	{#each visible as cursor (cursor.user_id)}
		<div
			class="cursor"
			style={`left:${cursor.x * 100}%;top:${cursor.y * 100}%;--cursor-color:${colorFor(cursor.user_id)}`}
		>
			<svg viewBox="0 0 16 16" width="16" height="16">
				<path
					d="M1 1l5.2 13.2 2.1-5.9 5.9-2.1L1 1z"
					fill="var(--cursor-color)"
					stroke="white"
					stroke-width="1"
				/>
			</svg>
			<span class="label">{cursor.display_name || 'Someone'}</span>
		</div>
	{/each}
</div>

<style>
	.cursor-layer {
		position: absolute;
		inset: 0;
		z-index: 15;
		pointer-events: none;
		overflow: hidden;
	}

	.cursor {
		position: absolute;
		display: flex;
		align-items: flex-start;
		gap: 2px;
		transform: translate(-2px, -2px);
		transition:
			left 90ms linear,
			top 90ms linear;
		will-change: left, top;
	}

	.label {
		margin-top: 10px;
		padding: 1px 6px;
		border-radius: 5px;
		background: var(--cursor-color);
		color: var(--lacard-on-color);
		font-size: 0.64rem;
		font-weight: 600;
		white-space: nowrap;
		box-shadow: 0 2px 8px color-mix(in srgb, var(--lacard-shadow-color) 20%, transparent);
	}

	@media (prefers-reduced-motion: reduce) {
		.cursor {
			transition: none;
		}
	}
</style>
