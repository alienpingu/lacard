type ClickOutsideHandler = (event: MouseEvent) => void;

/**
 * Calls `handler` when a click lands outside `node`.
 *
 * The handler runs during the capture phase so overlays close before the click
 * can activate anything underneath. Clicks inside `node` (including inside a
 * shadow root hosted by a child) are ignored.
 */
export function clickOutside(node: HTMLElement, handler: ClickOutsideHandler) {
	let current = handler;

	function onDocumentClick(event: MouseEvent) {
		const target = event.target;
		if (!(target instanceof Node)) return;
		if (node.contains(target)) return;
		if (typeof event.composedPath === 'function' && event.composedPath().includes(node)) return;
		current(event);
	}

	document.addEventListener('click', onDocumentClick, true);

	return {
		update(next: ClickOutsideHandler) {
			current = next;
		},
		destroy() {
			document.removeEventListener('click', onDocumentClick, true);
		}
	};
}
