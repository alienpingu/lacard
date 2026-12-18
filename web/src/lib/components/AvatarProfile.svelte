<script lang="ts">
	import { tick } from 'svelte';

	import { clickOutside } from '$lib/actions/clickOutside';

	import Avatar from './Avatar.svelte';

	let {
		name,
		email = '',
		size = 30,
		align = 'left'
	}: {
		name: string;
		email?: string;
		size?: number;
		align?: 'left' | 'right';
	} = $props();

	let open = $state(false);
	let trigger: HTMLButtonElement | undefined = $state();
	let panel: HTMLDivElement | undefined = $state();
	const panelId = `avatar-profile-${Math.random().toString(36).slice(2, 9)}`;

	function close(restoreFocus = true): void {
		if (!open) return;
		open = false;
		if (restoreFocus) trigger?.focus();
	}

	async function toggle(): Promise<void> {
		if (open) {
			close();
			return;
		}
		open = true;
		await tick();
		panel?.focus();
	}

	function handleKeydown(event: KeyboardEvent): void {
		if (event.key === 'Escape' && open) {
			event.preventDefault();
			event.stopPropagation();
			close();
		}
	}
</script>

<svelte:window onkeydown={handleKeydown} />

<div class="avatar-profile" use:clickOutside={() => close(false)}>
	<button
		type="button"
		class="avatar-trigger"
		aria-haspopup="dialog"
		aria-expanded={open}
		aria-controls={panelId}
		aria-label={`Show profile for ${name}`}
		bind:this={trigger}
		onclick={() => void toggle()}
	>
		<Avatar {name} {size} title={`${name}${email ? ` · ${email}` : ''}`} />
	</button>

	{#if open}
		<div
			id={panelId}
			class="profile-panel"
			class:right={align === 'right'}
			role="dialog"
			aria-label={`Profile for ${name}`}
			tabindex="-1"
			bind:this={panel}
		>
			<div class="profile-head">
				<Avatar {name} size={40} title={name} />
				<div>
					<strong>{name}</strong>
					<span>{email || 'No email available'}</span>
				</div>
			</div>
		</div>
	{/if}
</div>

<style>
	.avatar-profile {
		position: relative;
		display: inline-flex;
	}

	.avatar-trigger {
		display: inline-flex;
		padding: 0;
		border: 0;
		border-radius: 50%;
		background: transparent;
		color: inherit;
		cursor: pointer;
	}

	.avatar-trigger:focus-visible {
		outline: 2px solid var(--element-active-color);
		outline-offset: 2px;
	}

	.profile-panel {
		position: absolute;
		top: calc(100% + 8px);
		left: 0;
		z-index: 70;
		min-width: 220px;
		max-width: 280px;
		padding: 12px;
		border: 1px solid var(--lacard-border-strong);
		border-radius: 12px;
		background: var(--container-section-color);
		box-shadow: 0 18px 48px rgb(0 0 0 / 32%);
	}

	.profile-panel.right {
		left: auto;
		right: 0;
	}

	.profile-head {
		display: flex;
		align-items: center;
		gap: 10px;
		min-width: 0;
	}

	.profile-head > div {
		display: flex;
		flex-direction: column;
		gap: 2px;
		min-width: 0;
	}

	.profile-head strong {
		font-size: 0.84rem;
	}

	.profile-head span {
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
		font-size: 0.74rem;
		opacity: 0.65;
	}
</style>
