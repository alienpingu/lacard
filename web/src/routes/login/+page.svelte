<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { errorMessage } from '$lib/api/client';
	import OAuthButtons from '$lib/components/OAuthButtons.svelte';
	import { session } from '$lib/stores/session.svelte';
	import { onMount } from 'svelte';

	let email = $state('');
	let password = $state('');
	let error = $state<string | null>(null);
	let submitting = $state(false);

	onMount(() => {
		void (async () => {
			if (!session.ready) await session.refresh();
			if (session.user) await goto('/boards');
		})();
	});

	async function submit(event: SubmitEvent): Promise<void> {
		event.preventDefault();
		error = null;
		submitting = true;
		try {
			await session.login(email, password);
			await goto('/boards');
		} catch (err) {
			error = errorMessage(err);
		} finally {
			submitting = false;
		}
	}
</script>

<svelte:head>
	<title>Sign in · LaCard</title>
</svelte:head>

<main class="auth-page">
	<div class="auth-glow" aria-hidden="true"></div>

	<section class="auth-card">
		<a class="brand" href="/">
			<span class="brand-mark" aria-hidden="true">L</span>
			<span>LaCard</span>
		</a>

		<header>
			<p class="eyebrow">Welcome back</p>
			<h1>Sign in to your boards</h1>
			<p class="sub">Cards, sub-cards, checklists, tags, and due dates — all in one place.</p>
		</header>

		{#if error}
			<div class="error" role="alert">{error}</div>
		{:else if page.url.searchParams.get('oauth_error')}
			<div class="error" role="alert">{page.url.searchParams.get('oauth_error')}</div>
		{/if}

		<form onsubmit={submit}>
			<label>
				<span>Email</span>
				<input
					type="email"
					bind:value={email}
					autocomplete="email"
					required
					placeholder="you@example.com"
				/>
			</label>
			<label>
				<span>Password</span>
				<input
					type="password"
					bind:value={password}
					autocomplete="current-password"
					required
					placeholder="Your password"
				/>
			</label>
			<button type="submit" class="primary" disabled={submitting}>
				{submitting ? 'Signing in…' : 'Sign in'}
			</button>
		</form>

		<OAuthButtons />

		<p class="switch">New here? <a href="/register">Create an account</a></p>
		<a class="back" href="/">← Back to home</a>
	</section>
</main>

<style>
	.auth-page {
		position: relative;
		display: grid;
		place-items: center;
		min-height: 100dvh;
		padding: 24px;
		overflow: hidden;
	}

	.auth-glow {
		position: fixed;
		inset: 0;
		z-index: -1;
		background:
			radial-gradient(
				circle at 18% 12%,
				color-mix(in srgb, currentColor 9%, transparent),
				transparent 42%
			),
			radial-gradient(
				circle at 84% 88%,
				color-mix(in srgb, currentColor 6%, transparent),
				transparent 40%
			);
	}

	.auth-card {
		width: min(100%, 430px);
		padding: 30px;
		border: 1px solid var(--lacard-border);
		border-radius: 16px;
		background: color-mix(in srgb, var(--container-section-color) 74%, transparent);
		box-shadow: 0 24px 80px rgb(0 0 0 / 22%);
		backdrop-filter: blur(10px);
	}

	.brand {
		display: inline-flex;
		align-items: center;
		gap: 9px;
		margin-bottom: 26px;
		font-weight: 600;
		letter-spacing: -0.02em;
		text-decoration: none;
	}

	.brand-mark {
		display: inline-grid;
		place-items: center;
		width: 30px;
		height: 30px;
		border-radius: 9px;
		background: var(--element-active-color);
		color: var(--container-backdrop-color);
		font-size: 0.9rem;
		font-weight: 700;
	}

	.eyebrow {
		margin: 0 0 4px;
		font-size: 0.66rem;
		font-weight: 600;
		letter-spacing: 0.16em;
		text-transform: uppercase;
		opacity: 0.45;
	}

	h1 {
		margin: 0;
		font-size: 1.6rem;
		line-height: 1.1;
		letter-spacing: -0.035em;
	}

	.sub {
		margin: 9px 0 0;
		font-size: 0.83rem;
		line-height: 1.55;
		opacity: 0.58;
	}

	.error {
		margin-top: 18px;
		padding: 10px 12px;
		border: 1px solid color-mix(in srgb, var(--alert-error-color, #ff5630) 45%, transparent);
		border-radius: 8px;
		background: color-mix(in srgb, var(--alert-error-color, #ff5630) 9%, transparent);
		font-size: 0.8rem;
	}

	form {
		display: flex;
		flex-direction: column;
		gap: 13px;
		margin-top: 20px;
	}

	label {
		display: flex;
		flex-direction: column;
		gap: 6px;
		font-size: 0.76rem;
		font-weight: 500;
	}

	label span {
		opacity: 0.62;
	}

	input {
		width: 100%;
		min-height: 40px;
	}

	.primary {
		min-height: 42px;
		margin-top: 4px;
		border: 0;
		border-radius: 8px;
		background: var(--element-active-color);
		color: var(--container-backdrop-color);
		font-size: 0.85rem;
		font-weight: 600;
	}

	.primary:disabled {
		opacity: 0.55;
		cursor: wait;
	}

	.switch {
		margin: 18px 0 0;
		font-size: 0.8rem;
		opacity: 0.62;
		text-align: center;
	}

	.switch a {
		color: inherit;
		font-weight: 600;
	}

	.back {
		display: block;
		margin-top: 16px;
		font-size: 0.75rem;
		text-align: center;
		text-decoration: none;
		opacity: 0.45;
	}

	.back:hover {
		opacity: 0.8;
	}
</style>
