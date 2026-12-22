<script lang="ts">
	import type { BoardStore } from '$lib/stores/board.svelte';
	import { clickOutside } from '$lib/actions/clickOutside';

	import Icon from './Icon.svelte';

	let { store }: { store: BoardStore } = $props();

	let open = $state(false);
	let busy = $state(false);
	let error = $state<string | null>(null);
	let notice = $state<string | null>(null);
	let target = $state<Record<string, string>>({});

	function nodeCount(node: { children?: unknown[] | null }): number {
		const children = (node.children ?? []) as { children?: unknown[] | null }[];
		return children.reduce((total, child) => total + 1 + nodeCount(child), 0);
	}

	function handleWindowKeydown(event: KeyboardEvent): void {
		if (event.key === 'Escape' && open) open = false;
	}

	async function toggle(): Promise<void> {
		open = !open;
		if (open) await store.loadTemplates();
	}

	async function add(templateId: string): Promise<void> {
		const columnId = target[templateId] ?? store.columns[0]?.id ?? '';
		if (!columnId) {
			error = 'Add a column first.';
			return;
		}
		busy = true;
		error = null;
		notice = null;
		try {
			await store.instantiateTemplate(templateId, columnId);
			notice = 'Card created from template.';
		} catch (err) {
			error = err instanceof Error ? err.message : 'Could not create the card';
		} finally {
			busy = false;
		}
	}

	async function remove(templateId: string, name: string): Promise<void> {
		if (!confirm(`Delete the template “${name}”?`)) return;
		busy = true;
		error = null;
		notice = null;
		try {
			await store.deleteTemplate(templateId);
			notice = `Deleted “${name}”.`;
		} catch (err) {
			error = err instanceof Error ? err.message : 'Could not delete the template';
		} finally {
			busy = false;
		}
	}
</script>

<svelte:window onkeydown={handleWindowKeydown} />

<div class="templates" use:clickOutside={() => (open = false)}>
	<button type="button" class="trigger" aria-expanded={open} onclick={() => void toggle()}>
		<Icon name="copy" size={15} /> Templates
	</button>

	{#if open}
		<div class="panel" role="dialog" aria-label="Card templates">
			<header>
				<div>
					<h2>Card templates</h2>
					<p>Reusable cards with their checklist, tags, and sub-cards.</p>
				</div>
				<button type="button" class="icon" aria-label="Close" onclick={() => (open = false)}>
					<Icon name="close" size={15} />
				</button>
			</header>

			{#if error}<p class="error" role="alert">{error}</p>{/if}
			{#if notice}<p class="notice" role="status">{notice}</p>{/if}

			{#if store.templates.length === 0}
				<p class="empty">No templates yet. Save one from a card.</p>
			{:else}
				<ul class="list">
					{#each store.templates as template (template.id)}
						<li>
							<div class="info">
								<strong>{template.name}</strong>
								<span class="meta">
									{template.payload.checklist?.length ?? 0} checklist ·
									{nodeCount(template.payload)} sub-cards
								</span>
							</div>
							<select
								value={target[template.id] ?? store.columns[0]?.id ?? ''}
								aria-label={`Column for ${template.name}`}
								onchange={(event) =>
									(target = { ...target, [template.id]: event.currentTarget.value })}
							>
								{#each store.columns as column (column.id)}
									<option value={column.id}>{column.title}</option>
								{/each}
							</select>
							<button
								type="button"
								class="small"
								disabled={busy || store.columns.length === 0}
								onclick={() => void add(template.id)}
							>
								Add
							</button>
							<button
								type="button"
								class="icon danger"
								aria-label={`Delete ${template.name}`}
								disabled={busy}
								onclick={() => void remove(template.id, template.name)}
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
	.templates {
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
		width: min(440px, 92vw);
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

	.list {
		display: flex;
		flex-direction: column;
		gap: 8px;
		margin: 0;
		padding: 0;
		list-style: none;
	}

	.list li {
		display: grid;
		grid-template-columns: minmax(0, 1fr) auto auto auto;
		align-items: center;
		gap: 6px;
	}

	.info {
		display: flex;
		flex-direction: column;
		min-width: 0;
	}

	.info strong {
		font-size: 0.8rem;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}

	.meta {
		font-size: 0.66rem;
		opacity: 0.5;
	}

	.list select {
		max-width: 120px;
		font-size: 0.72rem;
	}

	.small {
		font-size: 0.72rem;
		padding: 4px 9px;
	}

	.empty {
		margin: 0;
		font-size: 0.75rem;
		opacity: 0.5;
	}
</style>
