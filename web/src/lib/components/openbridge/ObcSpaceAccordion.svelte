<script lang="ts">
	import { untrack, type Snippet } from 'svelte';

	import Icon from '../Icon.svelte';

	let {
		title,
		href = '',
		count,
		open = true,
		compact = false,
		children
	}: {
		title: string;
		href?: string;
		count?: number;
		open?: boolean;
		compact?: boolean;
		children: Snippet;
	} = $props();

	let expanded = $state(untrack(() => open));
	const contentId = `space-accordion-${Math.random().toString(36).slice(2)}`;
	const initial = $derived(title.trim().charAt(0).toUpperCase() || '?');

	function toggle(): void {
		expanded = !expanded;
	}
</script>

<section class="space-accordion" class:open={expanded} class:compact>
	<div class="accordion-header">
		{#if href}
			<a
				class="title-link"
				{href}
				aria-label={compact ? `Space ${title}` : undefined}
				title={compact ? title : undefined}
			>
				{#if compact}
					<span class="title compact-initial" aria-hidden="true">{initial}</span>
				{:else}
					<span class="title">{title}</span>
					{#if count !== undefined}<span class="count" aria-hidden="true">{count}</span>{/if}
				{/if}
			</a>
		{:else if compact}
			<span class="title compact-initial" {title} aria-label={title}>{initial}</span>
		{:else}
			<span class="title">{title}</span>
		{/if}
		{#if !compact}
			<button
				type="button"
				class="toggle"
				aria-expanded={expanded}
				aria-controls={contentId}
				aria-label={expanded ? `Collapse ${title} boards` : `Expand ${title} boards`}
				onclick={toggle}
			>
				<Icon name="chevron" size={15} />
			</button>
		{/if}
	</div>

	{#if expanded}
		<div id={contentId} class="accordion-content" role="region" aria-label={`${title} boards`}>
			{@render children()}
		</div>
	{/if}
</section>

<style>
	.space-accordion {
		display: block;
		width: 100%;
		border-bottom: 1px solid var(--border-divider-color, var(--lacard-border));
	}

	.accordion-header {
		display: flex;
		align-items: center;
		gap: 2px;
		min-height: 32px;
		padding: 2px 2px 2px 6px;
		border-radius: 8px;
	}

	.accordion-header:hover {
		background: var(--flat-hover-background-color, var(--lacard-hover));
	}

	.title-link {
		display: flex;
		align-items: center;
		gap: 6px;
		flex: 1;
		min-width: 0;
		padding: 4px 2px;
		color: inherit;
		text-decoration: none;
		font-size: 0.73rem;
		font-weight: 600;
		letter-spacing: 0.08em;
		text-transform: uppercase;
		opacity: 0.72;
	}

	.title-link:hover,
	.title-link:focus-visible {
		opacity: 1;
	}

	.title {
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}

	.count {
		font-size: 0.64rem;
		letter-spacing: 0;
		opacity: 0.6;
	}

	.toggle {
		display: inline-grid;
		place-items: center;
		width: 26px;
		height: 26px;
		padding: 0;
		border: 0;
		border-radius: 6px;
		background: transparent;
		color: inherit;
		flex: none;
		opacity: 0.65;
	}

	.toggle:hover,
	.toggle:focus-visible {
		background: var(--lacard-hover);
		opacity: 1;
	}

	.toggle :global(svg) {
		transform: rotate(-90deg);
		transition: transform 120ms ease;
	}

	.space-accordion.open .toggle :global(svg) {
		transform: rotate(0deg);
	}

	.accordion-content {
		display: flex;
		flex-direction: column;
		gap: 2px;
		padding: 2px 0 6px;
	}

	.space-accordion.compact {
		border-bottom: 0;
	}

	.space-accordion.compact .accordion-header {
		justify-content: center;
		padding: 2px;
	}

	.space-accordion.compact .title-link {
		justify-content: center;
		flex: none;
		width: 42px;
		padding: 5px;
	}

	.compact-initial {
		display: grid;
		place-items: center;
		width: 28px;
		height: 28px;
		border-radius: 7px;
		background: color-mix(in srgb, var(--accent) 16%, var(--lacard-surface));
		color: var(--lacard-accent-hover);
		font-size: 0.78rem;
		font-weight: 700;
		letter-spacing: 0;
		text-transform: uppercase;
		opacity: 1;
	}

	@media (prefers-reduced-motion: reduce) {
		.toggle :global(svg) {
			transition: none;
		}
	}
</style>
