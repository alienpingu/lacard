<script lang="ts">
	import type { BoardStore } from '$lib/stores/board.svelte';
	import { clickOutside } from '$lib/actions/clickOutside';

	import Icon from './Icon.svelte';

	let { store }: { store: BoardStore } = $props();

	let open = $state(false);
	let name = $state('');
	let color = $state('#6554c0');
	let busy = $state(false);
	let error = $state<string | null>(null);

	async function run(action: () => Promise<void>): Promise<void> {
		busy = true;
		error = null;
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
			await store.createMemberTag(value, color);
			name = '';
		});
	}

	function handleWindowKeydown(event: KeyboardEvent): void {
		if (event.key === 'Escape' && open) open = false;
	}

	function assigned(memberId: string): string[] {
		return store.memberTagAssignments
			.filter((assignment) => assignment.user_id === memberId)
			.map((assignment) => assignment.tag_id);
	}

	async function toggleAssignment(
		memberId: string,
		tagId: string,
		checked: boolean
	): Promise<void> {
		const current = assigned(memberId);
		const next = checked ? [...new Set([...current, tagId])] : current.filter((id) => id !== tagId);
		await run(() => store.setMemberTags(memberId, next));
	}

	async function rename(tagId: string, value: string, tagColor: string): Promise<void> {
		if (!value.trim()) return;
		await run(() => store.updateMemberTag(tagId, value.trim(), tagColor));
	}

	async function recolor(tagId: string, value: string, tagName: string): Promise<void> {
		await run(() => store.updateMemberTag(tagId, tagName, value));
	}

	async function remove(tagId: string, tagName: string): Promise<void> {
		if (!confirm(`Delete the member tag “${tagName}”? Assignments are removed.`)) return;
		await run(() => store.deleteMemberTag(tagId));
	}
</script>

<svelte:window onkeydown={handleWindowKeydown} />

{#if store.board?.role === 'owner'}
	<div class="member-labels" use:clickOutside={() => (open = false)}>
		<button type="button" class="trigger" aria-expanded={open} onclick={() => (open = !open)}>
			<Icon name="tag" size={15} /> Member tags
		</button>

		{#if open}
			<div class="panel" role="dialog" aria-label="Member tags">
				<header>
					<div>
						<h2>Member tags</h2>
						<p>Board-scoped tags shown next to member avatars.</p>
					</div>
					<button type="button" class="icon" aria-label="Close" onclick={() => (open = false)}>
						<Icon name="close" size={15} />
					</button>
				</header>

				{#if error}<p class="error" role="alert">{error}</p>{/if}

				<form class="create" onsubmit={create}>
					<input type="color" bind:value={color} aria-label="Tag color" />
					<input bind:value={name} placeholder="New tag" maxlength="40" />
					<button type="submit" disabled={busy || !name.trim()}>Add</button>
				</form>

				{#if store.memberTags.length === 0}
					<p class="empty">No member tags yet.</p>
				{:else}
					<ul class="tags">
						{#each store.memberTags as tag (tag.id)}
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
								<button
									type="button"
									class="icon danger"
									aria-label={`Delete ${tag.name}`}
									disabled={busy}
									onclick={() => remove(tag.id, tag.name)}
								>
									<Icon name="trash" size={13} />
								</button>
							</li>
						{/each}
					</ul>

					<h3>Assignments</h3>
					<ul class="members">
						{#each store.members as member (member.user_id)}
							<li>
								<span class="member-name">{member.display_name}</span>
								<span class="checks">
									{#each store.memberTags as tag (tag.id)}
										<label style={`--tag:${tag.color}`}>
											<input
												type="checkbox"
												checked={assigned(member.user_id).includes(tag.id)}
												disabled={busy}
												onchange={(event) =>
													toggleAssignment(member.user_id, tag.id, event.currentTarget.checked)}
											/>
											<span>{tag.name}</span>
										</label>
									{/each}
								</span>
							</li>
						{/each}
					</ul>
				{/if}
			</div>
		{/if}
	</div>
{/if}

<style>
	.member-labels {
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
		width: min(360px, 92vw);
		max-height: 70vh;
		overflow-y: auto;
		padding: 14px;
		border: 1px solid var(--lacard-border-strong);
		border-radius: 12px;
		background: var(--container-section-color);
		box-shadow: 0 20px 60px rgb(0 0 0 / 35%);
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
	}

	.icon.danger {
		color: var(--alert-error-color, #ff5630);
	}

	.create {
		display: flex;
		gap: 5px;
		margin-bottom: 10px;
	}

	.create input[type='color'] {
		width: 34px;
		padding: 2px;
	}

	.create input:not([type='color']) {
		flex: 1;
		min-width: 0;
	}

	button {
		border: 1px solid var(--lacard-border);
		border-radius: 7px;
		background: transparent;
		color: inherit;
		font-size: 0.74rem;
	}

	.tags {
		display: flex;
		flex-direction: column;
		gap: 5px;
		margin: 0 0 12px;
		padding: 0;
		list-style: none;
	}

	.tags li {
		display: flex;
		align-items: center;
		gap: 5px;
	}

	.tags input[type='color'] {
		width: 30px;
		padding: 2px;
	}

	.tags input:not([type='color']) {
		flex: 1;
		min-width: 0;
	}

	h3 {
		margin: 0 0 6px;
		font-size: 0.66rem;
		letter-spacing: 0.1em;
		text-transform: uppercase;
		opacity: 0.5;
	}

	.members {
		display: flex;
		flex-direction: column;
		gap: 8px;
		margin: 0;
		padding: 0;
		list-style: none;
	}

	.members li {
		display: flex;
		flex-direction: column;
		gap: 4px;
	}

	.member-name {
		font-size: 0.78rem;
		font-weight: 600;
	}

	.checks {
		display: flex;
		flex-wrap: wrap;
		gap: 6px;
	}

	.checks label {
		display: inline-flex;
		align-items: center;
		gap: 3px;
		padding: 2px 6px;
		border-radius: 999px;
		background: color-mix(in srgb, var(--tag) 16%, transparent);
		font-size: 0.7rem;
	}

	.checks input {
		accent-color: var(--tag);
	}

	.empty,
	.error {
		margin: 0 0 8px;
		font-size: 0.75rem;
		opacity: 0.6;
	}

	.error {
		color: var(--alert-error-color, #ff5630);
	}
</style>
