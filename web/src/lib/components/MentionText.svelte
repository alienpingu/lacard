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
		padding: 0 3px;
		border-radius: 4px;
		background: color-mix(in srgb, var(--element-active-color) 14%, transparent);
		font-weight: 600;
	}

	.link {
		color: inherit;
		text-decoration: underline;
		text-underline-offset: 2px;
		overflow-wrap: anywhere;
	}
</style>
