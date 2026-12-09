<script lang="ts">
	import { onMount } from 'svelte';

	let providers = $state<string[]>([]);

	const names: Record<string, string> = {
		google: 'Google',
		github: 'GitHub'
	};

	onMount(() => {
		void (async () => {
			try {
				const response = await fetch('/api/v1/auth/oauth/providers');
				if (!response.ok) return;
				const data = (await response.json()) as { items: string[] };
				providers = data.items ?? [];
			} catch {
				// Social login is optional.
			}
		})();
	});
</script>

{#if providers.length > 0}
	<div class="oauth">
		<div class="divider"><span>or continue with</span></div>
		<div class="buttons">
			{#each providers as provider (provider)}
				<a class={`provider ${provider}`} href={`/api/v1/auth/oauth/${provider}/start`}>
					{names[provider] ?? provider}
				</a>
			{/each}
		</div>
	</div>
{/if}

<style>
	.oauth {
		margin-top: 18px;
	}

	.divider {
		display: flex;
		align-items: center;
		gap: 10px;
		margin-bottom: 12px;
		font-size: 0.68rem;
		letter-spacing: 0.08em;
		text-transform: uppercase;
		opacity: 0.45;
	}

	.divider::before,
	.divider::after {
		content: '';
		flex: 1;
		height: 1px;
		background: var(--lacard-border);
	}

	.buttons {
		display: flex;
		flex-direction: column;
		gap: 7px;
	}

	.provider {
		display: flex;
		align-items: center;
		justify-content: center;
		min-height: 40px;
		border: 1px solid var(--lacard-border-strong);
		border-radius: 8px;
		color: inherit;
		font-size: 0.82rem;
		font-weight: 600;
		text-decoration: none;
	}

	.provider:hover {
		background: var(--lacard-hover);
	}
</style>
