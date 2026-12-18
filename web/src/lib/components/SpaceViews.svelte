<script lang="ts">
	import { setContext } from 'svelte';

	import type { Board, Member, Snapshot } from '$lib/api/types';
	import type { BoardStore, BoardViewMode } from '$lib/stores/board.svelte';
	import type { CalendarView } from '$lib/utils/calendar';
	import { mergeSpaceColumns, mergeSpaceMembers } from '$lib/utils/spaceViews';

	import BoardCalendar from './BoardCalendar.svelte';
	import BoardStats from './BoardStats.svelte';
	import BoardTable from './BoardTable.svelte';

	let {
		boards,
		snapshots,
		view,
		onRefresh
	}: {
		boards: Board[];
		snapshots: Record<string, Snapshot | undefined>;
		view: BoardViewMode;
		onRefresh?: () => Promise<void> | void;
	} = $props();

	const columns = $derived(mergeSpaceColumns(boards, snapshots));
	const members = $derived(mergeSpaceMembers(snapshots));
	const membersById = $derived(new Map(members.map((member) => [member.user_id, member])));
	let calendarView = $state<CalendarView>('month');
	let calendarAnchor = $state<Date>(new Date());

	async function updateCard(cardId: string, patch: { done?: boolean }): Promise<void> {
		const response = await fetch(`/api/v1/cards/${cardId}`, {
			method: 'PATCH',
			credentials: 'include',
			headers: { 'Content-Type': 'application/json' },
			body: JSON.stringify(patch)
		});
		if (!response.ok) throw new Error(`Could not update card (${response.status})`);
		await onRefresh?.();
	}

	const store = {
		boardId: '',
		get members(): Member[] {
			return members;
		},
		member(id: string | null | undefined): Member | undefined {
			return id ? membersById.get(id) : undefined;
		},
		get calendarView(): CalendarView {
			return calendarView;
		},
		set calendarView(next: CalendarView) {
			calendarView = next;
		},
		get calendarAnchor(): Date {
			return calendarAnchor;
		},
		set calendarAnchor(next: Date) {
			calendarAnchor = next;
		},
		updateCard
	};

	setContext('board', store as unknown as BoardStore);
</script>

{#if view === 'table'}
	<BoardTable {columns} />
{:else if view === 'calendar'}
	<BoardCalendar {columns} />
{:else if view === 'stats'}
	<BoardStats {columns} />
{/if}
