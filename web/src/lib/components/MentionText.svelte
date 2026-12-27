<script lang="ts">
	import { tokenizeText } from '$lib/utils/links';

	let { text }: { text: string } = $props();

	const tokens = $derived(tokenizeText(text));
</script>

{#each tokens as token, index (index)}
	{#if token.kind === 'mention'}
		<span class="mention">@{token.text}</span>
	{:else if token.kind === 'link'}
		<a class="link" href={token.href} target="_blank" rel="noopener noreferrer external">
			{token.text}
		</a>
	{:else}{token.text}{/if}
{/each}

<style>
	.mention {
		display: inline-block;
		padding: 0 5px;
		border: 1px solid color-mix(in srgb, var(--accent) 32%, transparent);
		border-radius: 999px;
		background: var(--accent-soft);
		color: var(--accent-hover);
		font-weight: 600;
		line-height: 1.35;
	}

	.link {
		color: inherit;
		text-decoration: underline;
		text-underline-offset: 2px;
		overflow-wrap: anywhere;
	}
</style>
