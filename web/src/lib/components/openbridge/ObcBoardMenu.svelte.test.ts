import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';

import ObcBoardMenu from './ObcBoardMenu.svelte';

const options = [
	{ value: 'copy', label: 'Copy board' },
	{ value: 'rename', label: 'Rename' },
	{ value: 'move-down', label: '↓ Move down' }
];

describe('ObcBoardMenu', () => {
	it('opens the OpenBridge menu and selects an action', async () => {
		const onselect = vi.fn();
		const screen = await render(ObcBoardMenu, {
			props: { boardName: 'Roadmap', options, onselect }
		});

		screen.container.style.marginLeft = '200px';
		const trigger = screen.getByRole('button', { name: 'Board actions for Roadmap' });
		await trigger.click();

		const menu = document.querySelector('obc-context-menu-input') as HTMLElement & {
			open: boolean;
			options: { value: string }[];
		};
		await expect.poll(() => menu.open).toBe(true);
		await expect.poll(() => getComputedStyle(menu).display).toBe('block');
		expect(getComputedStyle(menu).position).toBe('fixed');
		expect(getComputedStyle(menu).zIndex).toBe('1000');
		const triggerButton = screen.container.querySelector<HTMLButtonElement>('button.menu-trigger')!;
		await expect
			.poll(() => {
				const menuBox = menu.getBoundingClientRect();
				const triggerBox = triggerButton.getBoundingClientRect();
				return (
					menuBox.width > 0 &&
					menuBox.height > 0 &&
					menuBox.top >= triggerBox.bottom &&
					Math.abs(menuBox.right - triggerBox.right) < 2
				);
			})
			.toBe(true);
		const menuBox = menu.getBoundingClientRect();
		const topmost = document.elementFromPoint(menuBox.left + menuBox.width / 2, menuBox.top + 8);
		expect(topmost === menu || Boolean(topmost && menu.contains(topmost))).toBe(true);
		expect(menu.options.map((option) => option.value)).toEqual(['copy', 'rename', 'move-down']);

		menu.dispatchEvent(
			new CustomEvent('item-click', { detail: { value: 'copy', option: options[0] } })
		);
		await expect.poll(() => onselect.mock.calls.length).toBe(1);
		expect(onselect).toHaveBeenCalledWith('copy');
		await expect.poll(() => menu.open).toBe(false);
		await expect.poll(() => getComputedStyle(menu).display).toBe('none');
	});

	it('keeps the menu open for inside clicks and closes it on outside click or Escape', async () => {
		const screen = await render(ObcBoardMenu, {
			props: { boardName: 'Roadmap', options, onselect: vi.fn() }
		});

		const trigger = screen.getByRole('button', { name: 'Board actions for Roadmap' });
		const menu = document.querySelector('obc-context-menu-input') as HTMLElement & {
			open: boolean;
		};
		const outside = document.createElement('button');
		document.body.append(outside);
		try {
			await trigger.click();
			await expect.poll(() => menu.open).toBe(true);

			menu.click();
			expect(menu.open).toBe(true);

			outside.click();
			await expect.poll(() => menu.open).toBe(false);

			await trigger.click();
			await expect.poll(() => menu.open).toBe(true);
			window.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }));
			await expect.poll(() => menu.open).toBe(false);
		} finally {
			outside.remove();
		}
	});
});
