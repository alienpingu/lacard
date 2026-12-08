<script lang="ts">
	import { goto } from '$app/navigation';
	import { onMount } from 'svelte';

	import { APP_NAME, SOURCE_URL } from '$lib/app';
	import { session } from '$lib/stores/session.svelte';

	type Health = 'checking' | 'ok' | 'down';

	let health = $state<Health>('checking');

	onMount(() => {
		let cancelled = false;

		fetch('/healthz')
			.then((response) => {
				if (!cancelled) health = response.ok ? 'ok' : 'down';
			})
			.catch(() => {
				if (!cancelled) health = 'down';
			});

		void (async () => {
			if (!session.ready) await session.refresh();
			if (!cancelled && session.user) await goto('/boards');
		})();

		return () => {
			cancelled = true;
		};
	});
</script>

<svelte:head>
	<title>{APP_NAME} — minimal boards</title>
</svelte:head>

<main>
	<div class="backdrop" aria-hidden="true"></div>

	<section class="panel">
		<p class="eyebrow">Open source · self-hosted</p>

		<h1>Boards built for<br /><span>people and agents.</span></h1>

		<p class="lede">
			{APP_NAME} is a minimal Trello-like board with cards, sub-cards, checklists, tags, and due dates
			— one Go core, a REST API, a CLI, and MCP.
		</p>

		<dl class="status">
			<div>
				<dt>API</dt>
				<dd class:ok={health === 'ok'} class:down={health === 'down'}>
					<span class="dot" aria-hidden="true"></span>
					{health}
				</dd>
			</div>
			<div>
				<dt>Realtime</dt>
				<dd class="muted">Centrifugo · milestone 4</dd>
			</div>
		</dl>

		<div class="actions">
			<a class="button primary" href="/login">Sign in</a>
			<a class="button" href="/register">Create account</a>
			<a class="button ghost" href={SOURCE_URL} rel="external noreferrer">Source</a>
		</div>
	</section>

	<footer>
		<span>AGPL-3.0-only · OpenBridge 2.1.1</span>
		<span>{health === 'ok' ? 'API connected' : 'API not reachable'}</span>
	</footer>
</main>

<style>
	main {
		position: relative;
		min-height: 100dvh;
		display: grid;
		grid-template-rows: 1fr auto;
		padding: clamp(24px, 5vw, 72px);
		overflow: hidden;
		isolation: isolate;
	}

	.backdrop {
		position: fixed;
		inset: 0;
		z-index: -1;
		background:
			radial-gradient(
				circle at 15% 10%,
				color-mix(in srgb, currentColor 9%, transparent),
				transparent 45%
			),
			radial-gradient(
				circle at 85% 90%,
				color-mix(in srgb, currentColor 6%, transparent),
				transparent 40%
			);
		pointer-events: none;
	}

	.panel {
		width: min(100%, 880px);
		margin: auto;
		display: flex;
		flex-direction: column;
		gap: 28px;
	}

	.eyebrow {
		margin: 0;
		font-size: 0.75rem;
		font-weight: 600;
		letter-spacing: 0.18em;
		text-transform: uppercase;
		opacity: 0.55;
	}

	h1 {
		margin: 0;
		font-size: clamp(2.5rem, 7vw, 5.5rem);
		line-height: 0.98;
		letter-spacing: -0.04em;
		font-weight: 600;
	}

	h1 span {
		opacity: 0.5;
	}

	.lede {
		max-width: 58ch;
		margin: 0;
		font-size: clamp(1rem, 1.6vw, 1.2rem);
		line-height: 1.6;
		opacity: 0.72;
	}

	.status {
		display: flex;
		flex-wrap: wrap;
		gap: 12px;
		margin: 0;
	}

	.status > div {
		min-width: 180px;
		padding: 16px 18px;
		border: 1px solid color-mix(in srgb, currentColor 14%, transparent);
		border-radius: 10px;
		background: color-mix(in srgb, currentColor 3%, transparent);
	}

	dt {
		font-size: 0.7rem;
		letter-spacing: 0.14em;
		text-transform: uppercase;
		opacity: 0.5;
	}

	dd {
		margin: 8px 0 0;
		display: flex;
		align-items: center;
		gap: 8px;
		font-size: 0.95rem;
		text-transform: capitalize;
	}

	.dot {
		width: 8px;
		height: 8px;
		border-radius: 50%;
		background: currentColor;
		opacity: 0.35;
	}

	dd.ok .dot {
		background: #36b37e;
		opacity: 1;
	}

	dd.down .dot {
		background: #ff5630;
		opacity: 1;
	}

	dd.muted {
		opacity: 0.55;
	}

	.actions {
		display: flex;
		flex-wrap: wrap;
		gap: 12px;
	}

	.button {
		display: inline-flex;
		align-items: center;
		justify-content: center;
		min-height: 48px;
		padding: 0 22px;
		border: 1px solid color-mix(in srgb, currentColor 22%, transparent);
		border-radius: 8px;
		font-size: 0.95rem;
		font-weight: 600;
		text-decoration: none;
	}

	.button.primary {
		background: var(--element-active-color);
		color: var(--container-backdrop-color);
		border-color: transparent;
	}

	.button.ghost {
		border-color: transparent;
		opacity: 0.55;
	}

	.button.ghost:hover {
		background: var(--lacard-hover);
		opacity: 1;
	}

	footer {
		display: flex;
		flex-wrap: wrap;
		justify-content: space-between;
		gap: 12px;
		padding-top: 32px;
		font-size: 0.75rem;
		opacity: 0.45;
	}
</style>
