<script lang="ts">
	import { goto } from '$app/navigation';
	import { errorMessage } from '$lib/api/client';
	import OAuthButtons from '$lib/components/OAuthButtons.svelte';
	import { session } from '$lib/stores/session.svelte';
	import { onMount } from 'svelte';

	let displayName = $state('');
	let email = $state('');
	let password = $state('');
	let confirm = $state('');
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

		if (password.length < 12) {
			error = 'Password must be at least 12 characters.';
			return;
		}
		if (password !== confirm) {
			error = 'Passwords do not match.';
			return;
		}

		submitting = true;
		try {
			await session.register(email, password, displayName);
			await goto('/boards');
		} catch (err) {
			error = errorMessage(err);
		} finally {
			submitting = false;
		}
	}
</script>

<svelte:head>
	<title>Create account · LaCard</title>
</svelte:head>

<main class="auth-page">
	<div class="auth-glow" aria-hidden="true"></div>

	<section class="auth-card">
		<a class="brand" href="/">
			<span class="brand-mark" aria-hidden="true">L</span>
			<span>LaCard</span>
		</a>

		<header>
			<p class="eyebrow">Get started</p>
			<h1>Create your account</h1>
			<p class="sub">Boards for people and agents — with a CLI and MCP built in.</p>
		</header>

		{#if error}
			<div class="error" role="alert">{error}</div>
		{/if}

		<form onsubmit={submit}>
			<label>
				<span>Display name</span>
				<input
					bind:value={displayName}
					autocomplete="name"
					required
					maxlength="80"
					placeholder="Ada Lovelace"
				/>
			</label>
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
					autocomplete="new-password"
					required
					minlength="12"
					placeholder="At least 12 characters"
				/>
			</label>
			<label>
				<span>Confirm password</span>
				<input
					type="password"
					bind:value={confirm}
					autocomplete="new-password"
					required
					placeholder="Repeat the password"
				/>
			</label>
			<button type="submit" class="primary" disabled={submitting}>
				{submitting ? 'Creating…' : 'Create account'}
			</button>
		</form>

		<OAuthButtons />

		<p class="switch">Already have an account? <a href="/login">Sign in</a></p>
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
		width: min(100%, 450px);
		padding: 28px 30px;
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
		margin-bottom: 22px;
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
		font-size: 1.55rem;
		line-height: 1.1;
		letter-spacing: -0.035em;
	}

	.sub {
		margin: 8px 0 0;
		font-size: 0.82rem;
		line-height: 1.5;
		opacity: 0.58;
	}

	.error {
		margin-top: 16px;
		padding: 10px 12px;
		border: 1px solid color-mix(in srgb, var(--alert-error-color, #ff5630) 45%, transparent);
		border-radius: 8px;
		background: color-mix(in srgb, var(--alert-error-color, #ff5630) 9%, transparent);
		font-size: 0.8rem;
	}

	form {
		display: flex;
		flex-direction: column;
		gap: 11px;
		margin-top: 18px;
	}

	label {
		display: flex;
		flex-direction: column;
		gap: 5px;
		font-size: 0.75rem;
		font-weight: 500;
	}

	label span {
		opacity: 0.62;
	}

	input {
		width: 100%;
		min-height: 38px;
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
		margin: 16px 0 0;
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
		margin-top: 14px;
		font-size: 0.75rem;
		text-align: center;
		text-decoration: none;
		opacity: 0.45;
	}

	.back:hover {
		opacity: 0.8;
	}
</style>
