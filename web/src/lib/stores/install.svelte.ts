import { isStandalone } from '$lib/utils/pwa';

export type BeforeInstallPromptEvent = Event & {
	prompt: () => Promise<void>;
	userChoice: Promise<{ outcome: 'accepted' | 'dismissed'; platform: string }>;
};

let deferred = $state<BeforeInstallPromptEvent | null>(null);
let installed = $state(false);
let initialized = false;

function init(): void {
	if (initialized || typeof window === 'undefined') return;
	initialized = true;
	installed = isStandalone();
	window.addEventListener('beforeinstallprompt', (event) => {
		event.preventDefault();
		deferred = event as BeforeInstallPromptEvent;
	});
	window.addEventListener('appinstalled', () => {
		installed = true;
		deferred = null;
	});
}

async function promptInstall(): Promise<boolean> {
	if (!deferred) return false;
	const event = deferred;
	deferred = null;
	await event.prompt();
	const choice = await event.userChoice.catch(() => ({ outcome: 'dismissed' as const }));
	return choice.outcome === 'accepted';
}

export const install = {
	init,
	get available() {
		return deferred !== null;
	},
	get installed() {
		return installed;
	},
	promptInstall
};
