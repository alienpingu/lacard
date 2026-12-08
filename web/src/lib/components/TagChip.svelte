<script lang="ts">
	import type { Tag } from '$lib/api/types';

	let {
		tag,
		active = false,
		onclick
	}: {
		tag: Tag;
		active?: boolean;
		onclick?: () => void;
	} = $props();
</script>

{#if onclick}
	<button
		type="button"
		class="chip"
		class:active
		style={`--tag:${tag.color}`}
		title={tag.name}
		{onclick}
	>
		<span class="dot" aria-hidden="true"></span>{tag.name}
	</button>
{:else}
	<span class="chip" style={`--tag:${tag.color}`} title={tag.name}>
		<span class="dot" aria-hidden="true"></span>{tag.name}
	</span>
{/if}

<style>
	.chip {
		display: inline-flex;
		align-items: center;
		gap: 6px;
		min-height: 26px;
		padding: 3px 9px 3px 7px;
		border: 1px solid color-mix(in srgb, var(--tag) 45%, transparent);
		border-radius: 999px;
		background: color-mix(in srgb, var(--tag) 12%, transparent);
		color: inherit;
		font-size: 0.75rem;
		font-weight: 500;
		line-height: 1;
		white-space: nowrap;
	}

	button.chip {
		cursor: pointer;
	}

	button.chip:hover {
		background: color-mix(in srgb, var(--tag) 22%, transparent);
	}

	.chip.active {
		background: color-mix(in srgb, var(--tag) 30%, transparent);
		border-color: var(--tag);
	}

	.dot {
		width: 7px;
		height: 7px;
		border-radius: 50%;
		background: var(--tag);
		flex: none;
	}
</style>
