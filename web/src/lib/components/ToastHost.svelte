<script lang="ts">
	import { toasts } from '$lib/stores/toast.svelte';

	import Icon from './Icon.svelte';
</script>

<div class="toasts" aria-live="polite" aria-atomic="true">
	{#each toasts.items as toast (toast.id)}
		<div class="toast {toast.kind}" role="status">
			<span>{toast.message}</span>
			<button type="button" aria-label="Dismiss" onclick={() => toasts.dismiss(toast.id)}>
				<Icon name="close" size={14} />
			</button>
		</div>
	{/each}
</div>

<style>
	.toasts {
		position: fixed;
		right: 18px;
		bottom: 18px;
		z-index: 100;
		display: flex;
		flex-direction: column;
		gap: 8px;
		max-width: min(380px, calc(100vw - 36px));
	}

	.toast {
		display: flex;
		align-items: center;
		gap: 10px;
		padding: 10px 12px;
		border: 1px solid var(--lacard-border-strong);
		border-radius: 10px;
		background: var(--container-section-color);
		box-shadow: 0 12px 32px color-mix(in srgb, var(--lacard-shadow-color) 28%, transparent);
		font-size: 0.85rem;
	}

	.toast span {
		flex: 1;
	}

	.toast.error {
		border-color: color-mix(in srgb, var(--alert-error-color) 55%, transparent);
	}

	.toast.success {
		border-color: color-mix(in srgb, var(--alert-success-color) 55%, transparent);
	}

	.toast button {
		display: inline-flex;
		align-items: center;
		justify-content: center;
		width: 26px;
		height: 26px;
		border: 0;
		border-radius: 6px;
		background: transparent;
		color: inherit;
		opacity: 0.7;
	}

	.toast button:hover {
		opacity: 1;
		background: var(--lacard-hover);
	}
</style>
