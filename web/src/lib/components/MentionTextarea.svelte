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
		members,
		placement = 'bottom',
		submitOnEnter = false,
		resize = 'vertical',
		variant = 'field',
		minHeight,
		grow = false
	}: {
		value?: string;
		rows?: number;
		maxlength?: number;
		placeholder?: string;
		ariaLabel?: string;
		onblur?: () => void;
		members?: Member[];
		placement?: 'bottom' | 'top';
		submitOnEnter?: boolean;
		resize?: 'vertical' | 'none';
		variant?: 'field' | 'bare';
		minHeight?: number | string;
		grow?: boolean;
	} = $props();

	const store = getContext<BoardStore>('board');
	const availableMembers = $derived(members ?? store.members);
	const uid = Math.random().toString(36).slice(2, 8);
	const listboxId = `mention-suggestions-${uid}`;
	const minHeightStyle = $derived(
		minHeight === undefined
			? undefined
			: `min-height:${typeof minHeight === 'number' ? `${minHeight}px` : minHeight}`
	);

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
	const showSuggestions = $derived(suggestions.length > 0);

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
		if (query !== null && event.key === 'Escape') {
			event.preventDefault();
			event.stopPropagation();
			query = null;
			return;
		}
		if (query !== null && showSuggestions) {
			if (event.key === 'ArrowDown') {
				event.preventDefault();
				active = (active + 1) % suggestions.length;
			} else if (event.key === 'ArrowUp') {
				event.preventDefault();
				active = (active - 1 + suggestions.length) % suggestions.length;
			} else if (event.key === 'Enter' || event.key === 'Tab') {
				event.preventDefault();
				insert(suggestions[active]);
			}
			return;
		}
		if (
			submitOnEnter &&
			event.key === 'Enter' &&
			!event.shiftKey &&
			!event.isComposing &&
			textarea?.form
		) {
			event.preventDefault();
			textarea.form.requestSubmit();
		}
	}
</script>

<div
	class="mention-field"
	class:grow
	class:top={placement === 'top'}
	class:bare={variant === 'bare'}
>
	<textarea
		bind:this={textarea}
		bind:value
		{rows}
		{maxlength}
		{placeholder}
		aria-label={ariaLabel}
		role="combobox"
		aria-autocomplete="list"
		aria-expanded={query !== null && showSuggestions}
		aria-controls={query !== null && showSuggestions ? listboxId : undefined}
		aria-activedescendant={query !== null && showSuggestions ? `${listboxId}-${active}` : undefined}
		class:no-resize={resize === 'none'}
		style={minHeightStyle}
		oninput={detect}
		onclick={detect}
		onkeyup={(event) => {
			if (
				event.key !== 'ArrowDown' &&
				event.key !== 'ArrowUp' &&
				event.key !== 'Enter' &&
				event.key !== 'Escape' &&
				event.key !== 'Tab'
			)
				detect();
		}}
		onkeydown={keydown}
		onblur={() => {
			query = null;
			onblur?.();
		}}></textarea>

	{#if query !== null && showSuggestions}
		<ul id={listboxId} class="suggestions" role="listbox" aria-label="Mention a member">
			{#each suggestions as member, index (member.user_id)}
				<li>
					<button
						id={`${listboxId}-${index}`}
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
		display: block;
		width: 100%;
		min-width: 0;
	}

	.mention-field.grow {
		flex: 1;
		min-width: 0;
	}

	textarea {
		display: block;
		width: 100%;
		resize: vertical;
		font: inherit;
		padding: 8px 10px;
		border: 1px solid var(--normal-enabled-border-color, var(--lacard-border));
		border-radius: 8px;
		background: var(--normal-enabled-background-color, var(--lacard-surface));
		color: var(--on-normal-active-color, inherit);
		font-family: var(--global-typography-font-family, inherit);
		font-size: var(--global-typography-ui-body-font-size, 0.8rem);
		line-height: var(--global-typography-ui-body-line-height, 1.45);
	}

	textarea::placeholder {
		color: var(--element-inactive-color, currentColor);
		opacity: 0.6;
	}

	textarea:focus-visible {
		border-color: var(--border-focus-color, var(--lacard-focus));
		box-shadow: 0 0 0 2px
			color-mix(in srgb, var(--border-focus-color, var(--lacard-focus)) 25%, transparent);
		outline: none;
	}

	textarea.no-resize {
		resize: none;
	}

	.mention-field.bare textarea {
		border-color: transparent;
		background: transparent;
	}

	.mention-field.bare textarea:focus-visible {
		border-color: var(--border-focus-color, var(--lacard-focus));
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
		border: 1px solid var(--border-outline-color, var(--lacard-border-strong));
		border-radius: 8px;
		background: var(--container-background-color, var(--container-section-color));
		box-shadow: 0 16px 44px color-mix(in srgb, var(--lacard-shadow-color) 30%, transparent);
		list-style: none;
	}

	.mention-field.top .suggestions {
		top: auto;
		bottom: calc(100% + 4px);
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

	.suggestions button:hover {
		background: var(--flat-hover-background-color, var(--lacard-hover));
	}

	.suggestions button.active {
		background: var(--selected-enabled-background-color, var(--lacard-accent-soft));
		color: var(--on-selected-active-color, inherit);
	}

	.suggestions small {
		font-size: 0.66rem;
		opacity: 0.5;
	}
</style>
