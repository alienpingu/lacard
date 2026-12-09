<script lang="ts">
	let { text }: { text: string } = $props();

	type Part = { text: string; mention?: boolean };

	const MENTION = /@\[([^\]]*)\]\(([0-9a-fA-F-]{36})\)/g;

	const parts = $derived.by(() => {
		const result: Part[] = [];
		let last = 0;
		for (const match of text.matchAll(MENTION)) {
			const index = match.index ?? 0;
			if (index > last) result.push({ text: text.slice(last, index) });
			result.push({ text: match[1], mention: true });
			last = index + match[0].length;
		}
		if (last < text.length) result.push({ text: text.slice(last) });
		return result;
	});
</script>

{#each parts as part, index (index)}
	{#if part.mention}<span class="mention">@{part.text}</span>{:else}{part.text}{/if}
{/each}

<style>
	.mention {
		padding: 0 3px;
		border-radius: 4px;
		background: color-mix(in srgb, var(--element-active-color) 14%, transparent);
		font-weight: 600;
	}
</style>
