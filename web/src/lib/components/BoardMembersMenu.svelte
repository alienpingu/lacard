<script lang="ts">
	import { clickOutside } from '$lib/actions/clickOutside';
	import type { Member } from '$lib/api/types';

	import Icon from './Icon.svelte';

	let {
		members,
		canManage,
		canRemove,
		removingId = null,
		onRemove
	}: {
		members: Member[];
		canManage: boolean;
		canRemove: (member: Member) => boolean;
		removingId?: string | null;
		onRemove: (member: Member) => void | Promise<void>;
	} = $props();

	let open = $state(false);

	function handleKeydown(event: KeyboardEvent): void {
		if (event.key === 'Escape' && open) open = false;
	}
</script>

<svelte:window onkeydown={handleKeydown} />

{#if canManage}
	<div class="members-manager" use:clickOutside={() => (open = false)}>
		<button
			type="button"
			class="members-trigger"
			aria-label="Manage board members"
			title="Manage board members"
			aria-expanded={open}
			onclick={() => (open = !open)}
		>
			<Icon name="more" size={16} />
		</button>

		{#if open}
			<div class="members-panel" role="dialog" aria-label="Board members">
				<header>
					<h2>Board members</h2>
					<button
						type="button"
						class="close"
						aria-label="Close board members"
						onclick={() => (open = false)}
					>
						<Icon name="close" size={14} />
					</button>
				</header>
				<ul>
					{#each members as member (member.user_id)}
						<li>
							<span class="who">
								<strong>{member.display_name}</strong>
								<small>{member.email}</small>
							</span>
							{#if canRemove(member)}
								<button
									type="button"
									class="remove"
									disabled={removingId === member.user_id}
									onclick={() => {
										open = false;
										void onRemove(member);
									}}
								>
									{removingId === member.user_id ? 'Removing…' : 'Remove'}
								</button>
							{/if}
						</li>
					{/each}
				</ul>
			</div>
		{/if}
	</div>
{/if}

<style>
	.members-manager {
		position: relative;
		display: inline-flex;
	}

	.members-trigger {
		display: inline-grid;
		place-items: center;
		width: 28px;
		height: 28px;
		padding: 0;
		border: 1px solid var(--lacard-border);
		border-radius: 8px;
		background: transparent;
		color: inherit;
		opacity: 0.75;
	}

	.members-trigger:hover {
		background: var(--lacard-hover);
		opacity: 1;
	}

	.members-panel {
		position: absolute;
		z-index: 65;
		top: calc(100% + 8px);
		left: 0;
		width: min(320px, 90vw);
		max-height: 60vh;
		overflow-y: auto;
		padding: 12px;
		border: 1px solid var(--lacard-border-strong);
		border-radius: 12px;
		background: var(--container-section-color);
		box-shadow: 0 20px 60px color-mix(in srgb, var(--lacard-shadow-color) 35%, transparent);
	}

	header {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 8px;
		margin-bottom: 8px;
	}

	h2 {
		margin: 0;
		font-size: 0.88rem;
	}

	.close {
		display: inline-grid;
		place-items: center;
		width: 26px;
		height: 26px;
		padding: 0;
		border: 0;
		border-radius: 6px;
		background: transparent;
		color: inherit;
	}

	.close:hover {
		background: var(--lacard-hover);
	}

	ul {
		display: flex;
		flex-direction: column;
		gap: 2px;
		margin: 0;
		padding: 0;
		list-style: none;
	}

	li {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 10px;
		padding: 6px 2px;
	}

	.who {
		display: flex;
		flex-direction: column;
		gap: 1px;
		min-width: 0;
	}

	strong {
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
		font-size: 0.78rem;
	}

	small {
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
		font-size: 0.68rem;
		opacity: 0.55;
	}

	.remove {
		min-height: 28px;
		padding: 3px 8px;
		border: 1px solid color-mix(in srgb, var(--alert-error-color) 45%, transparent);
		border-radius: 7px;
		background: transparent;
		color: var(--alert-error-color);
		font-size: 0.72rem;
	}

	.remove:hover:not(:disabled) {
		background: color-mix(in srgb, var(--alert-error-color) 10%, transparent);
	}

	.remove:disabled {
		opacity: 0.5;
	}
</style>
