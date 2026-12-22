<script lang="ts">
	import '@fontsource/noto-sans/latin-400.css';
	import '@fontsource/noto-sans/latin-600.css';
	import '@oicl/openbridge-webcomponents/dist/openbridge.css';
	import '../app.css';

	import { onMount } from 'svelte';

	import ToastHost from '$lib/components/ToastHost.svelte';
	import { install } from '$lib/stores/install.svelte';
	import { theme } from '$lib/stores/theme.svelte';
	import { registerServiceWorker, syncPushSubscription } from '$lib/utils/pwa';

	import type { LayoutProps } from './$types';

	let { children }: LayoutProps = $props();

	onMount(() => {
		theme.init();
		install.init();
		void registerServiceWorker().then(() => {
			// Re-register an existing device subscription after login/startup.
			void syncPushSubscription().catch(() => {});
		});
	});
</script>

<svelte:head>
	<link rel="icon" href="/icon.png" />
	<link rel="manifest" href="/manifest.webmanifest" />
	<meta name="theme-color" content="#6554c0" />
	<link rel="apple-touch-icon" href="/icon-192.png" />
	<title>LaCard</title>
	<meta name="description" content="Minimal, real-time boards for people and agents." />
</svelte:head>

{@render children()}
<ToastHost />
