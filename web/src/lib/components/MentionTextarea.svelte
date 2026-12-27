<script lang="ts">
	import { getContext } from 'svelte';

	import type { Member } from '$lib/api/types';
	import type { BoardStore } from '$lib/stores/board.svelte';

	let {
		value = $bindable(''),
		rows = 4,
		maxlength = 20000,
		placeholder = '',
		ariaLabel = 'Text',
		onblur,
		members
	}: {
		value?: string;
		rows?: number;
		maxlength?: number;
		placeholder?: string;
		ariaLabel?: string;
		onblur?: () => void;
		members?: Member[];
	} = $props();

	const store = getContext<BoardStore>('board');
	const availableMembers = $derived(members ?? store.members);

	let textarea: HTMLTextAreaElement | undefined = $state();
	let query = $state<string | null>(null);
	let anchor = $state(0);
	let active = $state(0);

	const suggestions = $derived.by(() => {
		if (query === null) return [];
		const needle = query.toLowerCase();
		return availableMembers
			.filter(
				(member) =>
					member.display_name.toLowerCase().includes(needle) ||
					member.email.toLowerCase().includes(needle)
			)
			.slice(0, 6);
	});

	function detect(): void {
		if (!textarea) return;
		const caret = textarea.selectionStart ?? 0;
		const before = value.slice(0, caret);
		const match = before.match(/(?:^|\s)@([\p{L}\p{N}_-]*)$/u);
		if (!match) {
			query = null;
			return;
		}
		anchor = caret - match[1].length - 1;
		query = match[1];
		active = 0;
	}

	function insert(member: Member): void {
		if (!textarea) return;
		const caret = textarea.selectionStart ?? value.length;
		const token = `@[${member.display_name.replaceAll(']', ')')}](${member.user_id}) `;
		value = value.slice(0, anchor) + token + value.slice(caret);
		query = null;
		const next = anchor + token.length;
		requestAnimationFrame(() => {
			textarea?.focus();
			textarea?.setSelectionRange(next, next);
		});
	}

	function keydown(event: KeyboardEvent): void {
		if (query === null || suggestions.length === 0) return;
		if (event.key === 'ArrowDown') {
			event.preventDefault();
			active = (active + 1) % suggestions.length;
		} else if (event.key === 'ArrowUp') {
			event.preventDefault();
			active = (active - 1 + suggestions.length) % suggestions.length;
		} else if (event.key === 'Enter' || event.key === 'Tab') {
			event.preventDefault();
			insert(suggestions[active]);
		} else if (event.key === 'Escape') {
			query = null;
		}
	}
</script>

<div class="mention-field">
	<textarea
		bind:this={textarea}
		bind:value
		{rows}
		{maxlength}
		{placeholder}
		aria-label={ariaLabel}
		oninput={detect}
		onclick={detect}
		onkeyup={(event) => {
			if (event.key !== 'ArrowDown' && event.key !== 'ArrowUp' && event.key !== 'Enter') detect();
		}}
		onkeydown={keydown}
		onblur={() => {
			query = null;
			onblur?.();
		}}></textarea>

	{#if query !== null && suggestions.length > 0}
		<ul class="suggestions" role="listbox" aria-label="Mention a member">
			{#each suggestions as member, index (member.user_id)}
				<li>
					<button
						type="button"
						role="option"
						aria-selected={index === active}
						class:active={index === active}
						onmousedown={(event) => event.preventDefault()}
						onclick={() => insert(member)}
					>
						<span>{member.display_name}</span>
						<small>{member.email}</small>
					</button>
				</li>
			{/each}
		</ul>
	{/if}
</div>

<style>
	.mention-field {
		position: relative;
	}

	textarea {
		width: 100%;
		resize: vertical;
		font: inherit;
	}

	.suggestions {
		position: absolute;
		z-index: 30;
		left: 0;
		right: 0;
		top: calc(100% + 4px);
		max-height: 190px;
		overflow-y: auto;
		margin: 0;
		padding: 4px;
		border: 1px solid var(--lacard-border-strong);
		border-radius: 9px;
		background: var(--container-section-color);
		box-shadow: 0 16px 44px color-mix(in srgb, var(--lacard-shadow-color) 30%, transparent);
		list-style: none;
	}

	.suggestions button {
		display: flex;
		align-items: baseline;
		justify-content: space-between;
		gap: 8px;
		width: 100%;
		padding: 6px 8px;
		border: 0;
		border-radius: 6px;
		background: transparent;
		color: inherit;
		text-align: left;
		font-size: 0.8rem;
	}

	.suggestions button:hover,
	.suggestions button.active {
		background: var(--lacard-hover);
	}

	.suggestions small {
		font-size: 0.66rem;
		opacity: 0.5;
	}
</style>
