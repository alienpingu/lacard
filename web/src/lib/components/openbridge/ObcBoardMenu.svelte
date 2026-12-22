<script lang="ts">
	import '@oicl/openbridge-webcomponents/dist/components/context-menu-input/context-menu-input.js';
	import type {
		ContextMenuOption,
		ObcContextMenuInputItemClickEvent
	} from '@oicl/openbridge-webcomponents/dist/components/context-menu-input/context-menu-input.js';

	import Icon from '../Icon.svelte';

	type MenuElement = HTMLElement & {
		open: boolean;
		softDismiss: boolean;
		type: string;
		options: ContextMenuOption[];
		selectedValues: string[];
		focusFirstItem?: () => void;
	};

	function portal(node: HTMLElement) {
		document.body.appendChild(node);
		return {
			destroy() {
				node.remove();
			}
		};
	}

	let {
		boardName,
		options,
		menuType = 'regular',
		label = 'Board actions',
		onselect
	}: {
		boardName: string;
		options: ContextMenuOption[];
		menuType?: 'regular' | 'flyout';
		label?: string;
		onselect: (value: string) => void;
	} = $props();

	let menuOpen = $state(false);
	let trigger: HTMLButtonElement | undefined = $state();
	let element: MenuElement | undefined = $state();

	$effect(() => {
		if (!element) return;
		element.softDismiss = false;
		element.type = menuType;
		element.options = options;
		element.selectedValues = [];
	});

	function positionMenu(): void {
		if (!trigger || !element) return;
		const triggerBox = trigger.getBoundingClientRect();
		const menuBox = element.getBoundingClientRect();
		const width = menuBox.width || 180;
		const height = menuBox.height || options.length * 40 + 16;
		const gap = 4;
		const margin = 8;

		let left = triggerBox.right - width;
		left = Math.max(margin, Math.min(left, window.innerWidth - width - margin));
		let top = triggerBox.bottom + gap;
		if (top + height > window.innerHeight - margin) {
			top = Math.max(margin, triggerBox.top - height - gap);
		}

		element.style.left = `${Math.round(left)}px`;
		element.style.top = `${Math.round(top)}px`;
	}

	$effect(() => {
		if (!element) return;
		element.open = menuOpen;
		element.style.display = menuOpen ? 'block' : 'none';
		if (!menuOpen) return;

		positionMenu();
		let active = true;
		const frame = requestAnimationFrame(() => {
			if (!active) return;
			positionMenu();
			element?.focusFirstItem?.();
		});
		const reposition = () => positionMenu();
		window.addEventListener('resize', reposition);
		window.addEventListener('scroll', reposition, true);

		const handleOutsideClick = (event: MouseEvent) => {
			const target = event.target;
			if (!(target instanceof Node)) return;
			const path = typeof event.composedPath === 'function' ? event.composedPath() : [];
			if (
				trigger?.contains(target) ||
				element?.contains(target) ||
				path.includes(trigger as EventTarget) ||
				path.includes(element as EventTarget)
			) {
				return;
			}
			menuOpen = false;
		};
		document.addEventListener('click', handleOutsideClick, true);

		return () => {
			active = false;
			cancelAnimationFrame(frame);
			window.removeEventListener('resize', reposition);
			window.removeEventListener('scroll', reposition, true);
			document.removeEventListener('click', handleOutsideClick, true);
		};
	});

	$effect(() => {
		if (!element) return;
		const handleItemClick = (event: Event) => {
			const detail = (event as ObcContextMenuInputItemClickEvent).detail;
			// Flyout group headers only expand/collapse their sub-menu.
			if (detail?.option?.children?.length) return;
			menuOpen = false;
			if (detail?.value) onselect(detail.value);
		};
		const handleClose = () => {
			menuOpen = false;
		};
		const handleToggle = (event: Event) => {
			const newState = (event as Event & { newState?: string }).newState;
			if (newState === 'open') element?.focusFirstItem?.();
		};
		element.addEventListener('item-click', handleItemClick);
		element.addEventListener('close', handleClose);
		element.addEventListener('toggle', handleToggle);
		return () => {
			element?.removeEventListener('item-click', handleItemClick);
			element?.removeEventListener('close', handleClose);
			element?.removeEventListener('toggle', handleToggle);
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

<div class="board-menu" role="group" aria-label={`${label} for ${boardName}`}>
	<button
		bind:this={trigger}
		type="button"
		class="menu-trigger"
		aria-label={`${label} for ${boardName}`}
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

	<obc-context-menu-input bind:this={element} class="board-menu-panel" use:portal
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
		position: fixed;
		z-index: 1000;
		display: none;
		margin: 0;
		padding: 0;
		border: none;
		background: none;
		overflow: visible;
	}
</style>
