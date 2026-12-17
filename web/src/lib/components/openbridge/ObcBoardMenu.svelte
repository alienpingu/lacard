<script lang="ts">
	import '@oicl/openbridge-webcomponents/dist/components/context-menu-input/context-menu-input.js';
	import type {
		ContextMenuOption,
		ObcContextMenuInputItemClickEvent
	} from '@oicl/openbridge-webcomponents/dist/components/context-menu-input/context-menu-input.js';

	import { clickOutside } from '$lib/actions/clickOutside';

	import Icon from '../Icon.svelte';

	type MenuElement = HTMLElement & {
		open: boolean;
		softDismiss: boolean;
		type: string;
		options: ContextMenuOption[];
		selectedValues: string[];
		focusFirstItem?: () => void;
	};

	let {
		boardName,
		options,
		onselect
	}: {
		boardName: string;
		options: ContextMenuOption[];
		onselect: (value: string) => void;
	} = $props();

	let menuOpen = $state(false);
	let trigger: HTMLButtonElement | undefined = $state();
	let element: MenuElement | undefined = $state();

	$effect(() => {
		if (!element) return;
		element.softDismiss = false;
		element.type = 'regular';
		element.options = options;
		element.selectedValues = [];
	});

	$effect(() => {
		if (!element) return;
		element.open = menuOpen;
		if (menuOpen) {
			queueMicrotask(() => element?.focusFirstItem?.());
		}
	});

	$effect(() => {
		if (!element) return;
		const handleItemClick = (event: Event) => {
			const detail = (event as ObcContextMenuInputItemClickEvent).detail;
			menuOpen = false;
			if (detail?.value) onselect(detail.value);
		};
		const handleClose = () => {
			menuOpen = false;
		};
		element.addEventListener('item-click', handleItemClick);
		element.addEventListener('close', handleClose);
		return () => {
			element?.removeEventListener('item-click', handleItemClick);
			element?.removeEventListener('close', handleClose);
		};
	});

	function closeWithFocus(): void {
		if (!menuOpen) return;
		menuOpen = false;
		trigger?.focus();
	}

	function handleWindowKeydown(event: KeyboardEvent): void {
		if (event.key === 'Escape') closeWithFocus();
	}
</script>

<svelte:window onkeydown={handleWindowKeydown} />

<div
	class="board-menu"
	role="group"
	aria-label={`Board actions for ${boardName}`}
	use:clickOutside={() => {
		menuOpen = false;
	}}
>
	<button
		bind:this={trigger}
		type="button"
		class="menu-trigger"
		aria-label={`Board actions for ${boardName}`}
		aria-haspopup="menu"
		aria-expanded={menuOpen}
		onclick={() => (menuOpen = !menuOpen)}
		onkeydown={(event) => {
			if (event.key === 'ArrowDown') {
				event.preventDefault();
				menuOpen = true;
			}
		}}
	>
		<Icon name="more" size={16} />
	</button>

	<obc-context-menu-input bind:this={element} class="board-menu-panel" class:open={menuOpen}
	></obc-context-menu-input>
</div>

<style>
	.board-menu {
		position: relative;
		display: flex;
		align-items: center;
		flex: none;
	}

	.menu-trigger {
		display: inline-grid;
		place-items: center;
		width: 28px;
		height: 28px;
		padding: 4px;
		border: 0;
		border-radius: 6px;
		background: transparent;
		color: inherit;
		opacity: 0.68;
	}

	.menu-trigger:hover,
	.menu-trigger:focus-visible,
	.menu-trigger[aria-expanded='true'] {
		background: var(--lacard-hover);
		opacity: 1;
	}

	.board-menu-panel {
		position: absolute;
		top: calc(100% + 4px);
		right: 0;
		z-index: 60;
		display: none;
	}

	.board-menu-panel.open {
		display: block;
	}
</style>
