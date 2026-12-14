<script lang="ts">
	import '@fontsource/noto-sans/latin-400.css';
	import '@fontsource/noto-sans/latin-600.css';
	import '@oicl/openbridge-webcomponents/dist/openbridge.css';
	import '../app.css';

	import { onMount } from 'svelte';

	import favicon from '$lib/assets/favicon.svg';
	import ToastHost from '$lib/components/ToastHost.svelte';
	import { theme } from '$lib/stores/theme.svelte';

	import type { LayoutProps } from './$types';

	let { children }: LayoutProps = $props();

	onMount(() => {
		theme.init();
		if ('serviceWorker' in navigator) {
			void navigator.serviceWorker.register('/sw.js').catch(() => {
				// Push and installability stay optional.
			});
		}
	});
</script>

<svelte:head>
	<link rel="icon" href={favicon} />
	<link rel="manifest" href="/manifest.webmanifest" />
	<meta name="theme-color" content="#6554c0" />
	<link rel="apple-touch-icon" href="/icon.svg" />
	<title>LaCard</title>
	<meta name="description" content="Minimal, real-time boards for people and agents." />
</svelte:head>

{@render children()}
<ToastHost />
