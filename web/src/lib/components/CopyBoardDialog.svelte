<script lang="ts">
	import { boards } from '$lib/stores/boards.svelte';
	import { toasts } from '$lib/stores/toast.svelte';
	import type { Board } from '$lib/api/types';
	import { errorMessage } from '$lib/api/client';

	import Icon from './Icon.svelte';

	let {
		board,
		onclose,
		oncopied
	}: {
		board: Board;
		onclose: () => void;
		oncopied?: (board: Board) => void | Promise<void>;
	} = $props();

	let name = $state('');
	let targetSpaceId = $state('');
	let copying = $state(false);
	let error = $state<string | null>(null);
	let dialog: HTMLDivElement | undefined = $state();

	$effect(() => {
		// Initialise once for the board being copied.
		const sourceName = `${board.name} copy`;
		name = sourceName.slice(0, 100);
		targetSpaceId = '';
		document.body.style.overflow = 'hidden';
		return () => {
			document.body.style.overflow = '';
		};
	});

	$effect(() => {
		dialog?.focus();
	});

	async function submit(event: SubmitEvent): Promise<void> {
		event.preventDefault();
		if (copying) return;
		copying = true;
		error = null;
		try {
			const copied = await boards.copy(board.id, {
				name: name.trim() || undefined,
				targetSpaceId: targetSpaceId || undefined
			});
			toasts.push('Board copied.', 'success');
			await oncopied?.(copied);
			onclose();
		} catch (err) {
			error = errorMessage(err);
		} finally {
			copying = false;
		}
	}

	function handleKeydown(event: KeyboardEvent): void {
		if (event.key === 'Escape' && !copying) {
			event.stopPropagation();
			onclose();
		}
	}
</script>

<svelte:window onkeydown={handleKeydown} />

<button type="button" class="backdrop" aria-label="Close copy board dialog" onclick={onclose}
></button>

<div
	class="dialog"
	role="dialog"
	aria-modal="true"
	aria-labelledby="copy-board-title"
	tabindex="-1"
	bind:this={dialog}
>
	<header>
		<div>
			<h2 id="copy-board-title">Copy board</h2>
			<p>Copy columns, cards, checklists, tags, and templates. Comments and chat are not copied.</p>
		</div>
		<button type="button" class="icon" aria-label="Close" onclick={onclose}>
			<Icon name="close" size={16} />
		</button>
	</header>

	{#if error}<p class="error" role="alert">{error}</p>{/if}

	<form onsubmit={submit}>
		<label>
			<span>Board name</span>
			<input bind:value={name} maxlength="100" aria-label="Board name" />
		</label>

		<label>
			<span>Destination</span>
			<select bind:value={targetSpaceId} aria-label="Destination space">
				<option value="">No space</option>
				{#each boards.spaces as space (space.id)}
					<option value={space.id}>{space.name}</option>
				{/each}
			</select>
		</label>

		<div class="actions">
			<button type="button" onclick={onclose} disabled={copying}>Cancel</button>
			<button type="submit" class="primary" disabled={copying}>
				{copying ? 'Copying…' : 'Copy board'}
			</button>
		</div>
	</form>
</div>

<style>
	.backdrop {
		position: fixed;
		inset: 0;
		z-index: 70;
		border: 0;
		background: color-mix(in srgb, var(--lacard-shadow-color) 55%, transparent);
		backdrop-filter: blur(1px);
	}

	.dialog {
		position: fixed;
		top: 50%;
		left: 50%;
		z-index: 71;
		width: min(440px, calc(100vw - 32px));
		max-height: calc(100dvh - 48px);
		overflow: auto;
		transform: translate(-50%, -50%);
		padding: 18px;
		border: 1px solid var(--lacard-border-strong);
		border-radius: 14px;
		background: var(--container-section-color);
		box-shadow: 0 24px 64px color-mix(in srgb, var(--lacard-shadow-color) 40%, transparent);
	}

	.dialog:focus {
		outline: none;
	}

	header {
		display: flex;
		align-items: flex-start;
		justify-content: space-between;
		gap: 12px;
		margin-bottom: 14px;
	}

	h2 {
		margin: 0;
		font-size: 1rem;
		letter-spacing: -0.01em;
	}

	header p {
		margin: 5px 0 0;
		font-size: 0.76rem;
		line-height: 1.45;
		opacity: 0.62;
	}

	.icon {
		display: inline-grid;
		place-items: center;
		flex: none;
		width: 30px;
		height: 30px;
		padding: 0;
		border: 0;
		border-radius: 7px;
		background: transparent;
		color: inherit;
	}

	.icon:hover {
		background: var(--lacard-hover);
	}

	form {
		display: flex;
		flex-direction: column;
		gap: 12px;
	}

	label {
		display: flex;
		flex-direction: column;
		gap: 6px;
		font-size: 0.76rem;
	}

	label span {
		opacity: 0.65;
	}

	input,
	select {
		width: 100%;
		min-height: 36px;
		padding: 6px 9px;
		border: 1px solid var(--lacard-border-strong);
		border-radius: 8px;
		background: transparent;
		color: inherit;
		font: inherit;
	}

	.actions {
		display: flex;
		justify-content: flex-end;
		gap: 8px;
		margin-top: 4px;
	}

	.actions button {
		min-height: 34px;
		padding: 5px 12px;
		border: 1px solid var(--lacard-border);
		border-radius: 8px;
		background: transparent;
		color: inherit;
		font-size: 0.78rem;
	}

	.actions .primary {
		border-color: transparent;
		background: var(--element-active-color);
		color: var(--container-backdrop-color);
		font-weight: 600;
	}

	.error {
		margin: 0 0 10px;
		padding: 8px 10px;
		border: 1px solid color-mix(in srgb, var(--alert-error-color) 40%, transparent);
		border-radius: 8px;
		color: var(--alert-error-color);
		font-size: 0.76rem;
	}
</style>
