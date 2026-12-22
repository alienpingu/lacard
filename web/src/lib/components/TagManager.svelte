<script lang="ts">
	import type { BoardStore } from '$lib/stores/board.svelte';
	import { clickOutside } from '$lib/actions/clickOutside';
	import { DEFAULT_TAG_COLOR } from '$lib/utils/palette';
	import { flattenCards } from '$lib/utils/tree';

	import Icon from './Icon.svelte';

	let { store }: { store: BoardStore } = $props();

	let open = $state(false);
	let name = $state('');
	let color = $state(DEFAULT_TAG_COLOR);
	let busy = $state(false);
	let error = $state<string | null>(null);
	let notice = $state<string | null>(null);

	const counts = $derived.by(() => {
		const result: Record<string, number> = {};
		for (const { card } of flattenCards(store.columns)) {
			for (const tag of card.tags ?? []) {
				result[tag.id] = (result[tag.id] ?? 0) + 1;
			}
		}
		return result;
	});

	function handleWindowKeydown(event: KeyboardEvent): void {
		if (event.key === 'Escape' && open) open = false;
	}

	async function run(action: () => Promise<unknown>): Promise<void> {
		busy = true;
		error = null;
		notice = null;
		try {
			await action();
		} catch (err) {
			error = err instanceof Error ? err.message : 'Action failed';
		} finally {
			busy = false;
		}
	}

	async function create(event: SubmitEvent): Promise<void> {
		event.preventDefault();
		const value = name.trim();
		if (!value) return;
		await run(async () => {
			await store.createTag(value, color);
			name = '';
		});
	}

	async function rename(tagId: string, value: string, tagColor: string): Promise<void> {
		const next = value.trim();
		if (!next) return;
		await run(() => store.updateTag(tagId, { name: next, color: tagColor }));
	}

	async function recolor(tagId: string, value: string, tagName: string): Promise<void> {
		await run(() => store.updateTag(tagId, { name: tagName, color: value }));
	}

	async function detach(tagId: string, tagName: string): Promise<void> {
		const affected = counts[tagId] ?? 0;
		if (
			!confirm(
				`Remove the tag “${tagName}” from ${affected} ${affected === 1 ? 'card' : 'cards'}? The tag itself stays.`
			)
		) {
			return;
		}
		await run(async () => {
			const removed = await store.removeTagFromAllCards(tagId);
			notice = `Removed from ${removed} ${removed === 1 ? 'card' : 'cards'}.`;
		});
	}

	async function remove(tagId: string, tagName: string): Promise<void> {
		if (!confirm(`Delete the tag “${tagName}”? It is removed from every card.`)) return;
		await run(async () => {
			await store.deleteTag(tagId);
			notice = `Deleted “${tagName}”.`;
		});
	}
</script>

<svelte:window onkeydown={handleWindowKeydown} />

<div class="tag-manager" use:clickOutside={() => (open = false)}>
	<button type="button" class="trigger" aria-expanded={open} onclick={() => (open = !open)}>
		<Icon name="tag" size={15} /> Tags
	</button>

	{#if open}
		<div class="panel" role="dialog" aria-label="Board tags">
			<header>
				<div>
					<h2>Board tags</h2>
					<p>Tags applied to cards. Rename, recolor, or remove them.</p>
				</div>
				<button type="button" class="icon" aria-label="Close" onclick={() => (open = false)}>
					<Icon name="close" size={15} />
				</button>
			</header>

			{#if error}<p class="error" role="alert">{error}</p>{/if}
			{#if notice}<p class="notice" role="status">{notice}</p>{/if}

			<form class="create" onsubmit={create}>
				<input type="color" bind:value={color} aria-label="Tag color" />
				<input bind:value={name} placeholder="New tag" maxlength="40" aria-label="New tag name" />
				<button type="submit" disabled={busy || !name.trim()}>Add</button>
			</form>

			{#if store.tags.length === 0}
				<p class="empty">No tags yet.</p>
			{:else}
				<ul class="tags">
					{#each store.tags as tag (tag.id)}
						<li>
							<input
								type="color"
								value={tag.color}
								aria-label={`${tag.name} color`}
								onchange={(event) => recolor(tag.id, event.currentTarget.value, tag.name)}
							/>
							<input
								value={tag.name}
								maxlength="40"
								aria-label={`${tag.name} name`}
								onchange={(event) => rename(tag.id, event.currentTarget.value, tag.color)}
							/>
							<span class="count" title="Cards with this tag">{counts[tag.id] ?? 0}</span>
							<button
								type="button"
								class="icon"
								title="Remove from every card"
								aria-label={`Remove ${tag.name} from every card`}
								disabled={busy || (counts[tag.id] ?? 0) === 0}
								onclick={() => void detach(tag.id, tag.name)}
							>
								<Icon name="list" size={13} />
							</button>
							<button
								type="button"
								class="icon danger"
								title="Delete tag"
								aria-label={`Delete ${tag.name}`}
								disabled={busy}
								onclick={() => void remove(tag.id, tag.name)}
							>
								<Icon name="trash" size={13} />
							</button>
						</li>
					{/each}
				</ul>
			{/if}
		</div>
	{/if}
</div>

<style>
	.tag-manager {
		position: relative;
	}

	.trigger {
		display: inline-flex;
		align-items: center;
		gap: 6px;
		min-height: 32px;
		padding: 5px 10px;
		border: 1px solid var(--lacard-border);
		border-radius: 8px;
		background: transparent;
		color: inherit;
		font-size: 0.76rem;
	}

	.trigger:hover {
		background: var(--lacard-hover);
	}

	.panel {
		position: absolute;
		z-index: 55;
		top: calc(100% + 8px);
		right: 0;
		width: min(380px, 92vw);
		max-height: 70vh;
		overflow-y: auto;
		padding: 14px;
		border: 1px solid var(--lacard-border-strong);
		border-radius: 12px;
		background: var(--container-section-color);
		box-shadow: 0 20px 60px color-mix(in srgb, var(--lacard-shadow-color) 35%, transparent);
	}

	header {
		display: flex;
		align-items: flex-start;
		justify-content: space-between;
		gap: 10px;
		margin-bottom: 10px;
	}

	h2 {
		margin: 0;
		font-size: 0.9rem;
	}

	header p {
		margin: 3px 0 0;
		font-size: 0.7rem;
		opacity: 0.55;
	}

	.icon {
		border: 0;
		background: transparent;
		color: inherit;
		padding: 4px;
		border-radius: 6px;
	}

	.icon:hover {
		background: var(--lacard-hover);
	}

	.danger:hover {
		color: var(--alert-error-color);
	}

	.error,
	.notice {
		margin: 0 0 8px;
		font-size: 0.74rem;
	}

	.error {
		color: var(--alert-error-color);
	}

	.notice {
		color: var(--alert-success-color);
	}

	.create {
		display: flex;
		gap: 6px;
		margin-bottom: 10px;
	}

	.create input[type='color'] {
		width: 30px;
		padding: 2px;
	}

	.create input:not([type='color']) {
		flex: 1;
		min-width: 0;
	}

	.tags {
		display: flex;
		flex-direction: column;
		gap: 6px;
		margin: 0;
		padding: 0;
		list-style: none;
	}

	.tags li {
		display: flex;
		align-items: center;
		gap: 6px;
	}

	.tags input[type='color'] {
		width: 28px;
		padding: 2px;
		flex: none;
	}

	.tags input:not([type='color']) {
		flex: 1;
		min-width: 0;
	}

	.count {
		min-width: 22px;
		font-size: 0.7rem;
		opacity: 0.5;
		text-align: right;
	}

	.empty {
		margin: 0;
		font-size: 0.75rem;
		opacity: 0.5;
	}
</style>
