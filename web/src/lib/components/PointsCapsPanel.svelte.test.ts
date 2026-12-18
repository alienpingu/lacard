import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';

import type { BoardStore } from '$lib/stores/board.svelte';

import PointsCapsPanel from './PointsCapsPanel.svelte';

function fakeStore(role = 'owner') {
	const setBoardPointsCap = vi.fn(async () => {});
	const setColumnPointsCap = vi.fn(async () => {});
	const store = {
		board: { role },
		columns: [
			{
				id: 'col-1',
				board_id: 'board',
				title: 'Todo',
				position: 1024,
				cards: [],
				points_cap: null,
				points_usage: 3,
				created_at: '',
				updated_at: ''
			}
		],
		pointsCap: 10,
		pointsCapMode: 'warn',
		pointsUsage: 4,
		pointsResetEvery: null,
		pointsResetUnit: '',
		pointsResetAt: null,
		pointsOverCap: false,
		setBoardPointsCap,
		setColumnPointsCap
	};
	return { store: store as unknown as BoardStore, setBoardPointsCap, setColumnPointsCap };
}

describe('PointsCapsPanel', () => {
	it('hides the panel for non-owners', async () => {
		const { store } = fakeStore('member');
		const screen = await render(PointsCapsPanel, { props: { store } });
		expect(screen.container.querySelector('button.caps-trigger')).toBeNull();
	});

	it('saves board caps and column caps', async () => {
		const { store, setBoardPointsCap, setColumnPointsCap } = fakeStore();
		const screen = await render(PointsCapsPanel, { props: { store } });
		const trigger = screen.container.querySelector<HTMLButtonElement>('button.caps-trigger')!;
		expect(trigger.textContent).toContain('4/10 pt');
		trigger.click();
		await expect.poll(() => screen.container.querySelector('.caps-panel')).not.toBeNull();

		const capInput = screen.container.querySelector<HTMLInputElement>(
			'input[aria-label="Board total points cap"]'
		)!;
		capInput.value = '12';
		capInput.dispatchEvent(new Event('input', { bubbles: true }));
		const mode = screen.container.querySelector<HTMLSelectElement>(
			'select[aria-label="Cap enforcement mode"]'
		)!;
		mode.value = 'block';
		mode.dispatchEvent(new Event('change', { bubbles: true }));
		const reset = screen.container.querySelector<HTMLInputElement>(
			'input[aria-label="Reset interval"]'
		)!;
		reset.value = '14';
		reset.dispatchEvent(new Event('input', { bubbles: true }));
		screen.container
			.querySelector<HTMLFormElement>('form.cap-form')!
			.dispatchEvent(new Event('submit', { bubbles: true, cancelable: true }));
		await expect.poll(() => setBoardPointsCap.mock.calls.length).toBe(1);
		expect(setBoardPointsCap).toHaveBeenCalledWith({
			points_cap: 12,
			points_cap_mode: 'block',
			points_reset_every: 14,
			points_reset_unit: 'day'
		});

		const columnInput = screen.container.querySelector<HTMLInputElement>(
			'input[aria-label="Todo point cap"]'
		)!;
		columnInput.value = '4';
		columnInput.dispatchEvent(new Event('input', { bubbles: true }));
		screen.container
			.querySelector<HTMLFormElement>('form.column-row')!
			.dispatchEvent(new Event('submit', { bubbles: true, cancelable: true }));
		await expect.poll(() => setColumnPointsCap.mock.calls.length).toBe(1);
		expect(setColumnPointsCap).toHaveBeenCalledWith('col-1', 4);
	});
});
