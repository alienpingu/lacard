<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { onMount } from 'svelte';

	import { errorMessage } from '$lib/api/client';
	import type { Board, Snapshot, Space } from '$lib/api/types';
	import Icon from '$lib/components/Icon.svelte';
	import SpaceChatPanel from '$lib/components/SpaceChatPanel.svelte';
	import SpacePanel from '$lib/components/SpacePanel.svelte';
	import SpaceViews from '$lib/components/SpaceViews.svelte';
	import Spinner from '$lib/components/Spinner.svelte';
	import ObcTabRow from '$lib/components/openbridge/ObcTabRow.svelte';
	import { boards } from '$lib/stores/boards.svelte';
	import type { BoardViewMode } from '$lib/stores/board.svelte';
	import { toasts } from '$lib/stores/toast.svelte';

	let space = $state<Space | null>(null);
	let loading = $state(true);
	let error = $state<string | null>(null);
	let spaceView = $state<BoardViewMode>('board');
	let manageOpen = $state(false);
	let snapshots = $state<Record<string, Snapshot | undefined>>({});
	let snapshotsLoading = $state(false);
	let snapshotsError = $state<string | null>(null);
	let snapshotRequest = 0;
	let activeBoardId = $state('');
	let newBoardName = $state('');
	let addMemberEmail = $state('');
	let addExistingBoardId = $state('');
	let busy = $state(false);

	const spaceId = $derived(page.params.spaceId ?? '');
	const owner = $derived(space?.role === 'owner');
	const manager = $derived(space?.role === 'owner' || space?.role === 'admin');
	const spaceBoards = $derived(space?.boards ?? []);
	const viewTabs = [
		{ id: 'board', title: 'Board' },
		{ id: 'table', title: 'Table' },
		{ id: 'calendar', title: 'Calendar' },
		{ id: 'stats', title: 'Statistics' }
	];
	const availableBoards = $derived(
		boards.items.filter(
			(board) =>
				!board.space_id &&
				board.role === 'owner' &&
				!space?.boards?.some((item) => item.id === board.id)
		)
	);

	onMount(() => {
		void boards.load();
		void load();
	});

	async function load(): Promise<void> {
		loading = true;
		error = null;
		try {
			const response = await fetch(`/api/v1/spaces/${spaceId}`, {
				credentials: 'include'
			});
			if (!response.ok) throw new Error(`Space unavailable (${response.status})`);
			space = (await response.json()) as Space;
			if (!activeBoardId && space.boards?.[0]) activeBoardId = space.boards[0].id;
			void loadSnapshots(space.boards ?? []);
		} catch (err) {
			error = errorMessage(err);
		} finally {
			loading = false;
		}
	}

	async function loadSnapshots(boardList: Board[]): Promise<void> {
		const request = ++snapshotRequest;
		snapshotsLoading = true;
		snapshotsError = null;
		try {
			const entries = await Promise.all(
				boardList.map(async (board) => {
					const response = await fetch(`/api/v1/boards/${board.id}/snapshot`, {
						credentials: 'include'
					});
					if (!response.ok) throw new Error(`Could not load ${board.name} (${response.status})`);
					return [board.id, (await response.json()) as Snapshot] as const;
				})
			);
			if (request !== snapshotRequest) return;
			snapshots = Object.fromEntries(entries);
		} catch (err) {
			if (request !== snapshotRequest) return;
			snapshotsError = errorMessage(err);
		} finally {
			if (request === snapshotRequest) snapshotsLoading = false;
		}
	}

	async function act(action: () => Promise<unknown>, success?: string): Promise<void> {
		if (busy) return;
		busy = true;
		error = null;
		try {
			await action();
			if (success) toasts.push(success, 'success');
			await Promise.all([load(), boards.load(true)]);
		} catch (err) {
			error = errorMessage(err);
		} finally {
			busy = false;
		}
	}

	async function createBoard(event: SubmitEvent): Promise<void> {
		event.preventDefault();
		const name = newBoardName.trim();
		if (!name) return;
		await act(async () => {
			await boards.create(name, spaceId);
			newBoardName = '';
		}, 'Board created.');
	}

	async function addExistingBoard(event: SubmitEvent): Promise<void> {
		event.preventDefault();
		if (!addExistingBoardId) return;
		await act(async () => {
			const response = await fetch(`/api/v1/spaces/${spaceId}/boards`, {
				method: 'POST',
				credentials: 'include',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify({ board_id: addExistingBoardId })
			});
			if (!response.ok) throw new Error(`Could not add board (${response.status})`);
			addExistingBoardId = '';
		}, 'Board added to space.');
	}

	async function removeBoard(board: Board): Promise<void> {
		if (!confirm(`Remove “${board.name}” from this space? The board itself stays.`)) return;
		await act(async () => {
			const response = await fetch(`/api/v1/spaces/${spaceId}/boards/${board.id}`, {
				method: 'DELETE',
				credentials: 'include'
			});
			if (!response.ok) throw new Error(`Could not remove board (${response.status})`);
		}, 'Board removed from space.');
	}

	async function addMember(event: SubmitEvent): Promise<void> {
		event.preventDefault();
		const email = addMemberEmail.trim();
		if (!email) return;
		await act(async () => {
			const response = await fetch(`/api/v1/spaces/${spaceId}/members`, {
				method: 'POST',
				credentials: 'include',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify({ email })
			});
			if (!response.ok) throw new Error(`Could not add member (${response.status})`);
			addMemberEmail = '';
		}, 'Member added to space.');
	}

	async function changeRole(userId: string, role: string): Promise<void> {
		await act(async () => {
			const response = await fetch(`/api/v1/spaces/${spaceId}/members/${userId}`, {
				method: 'PATCH',
				credentials: 'include',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify({ role })
			});
			if (!response.ok) throw new Error(`Could not change role (${response.status})`);
		}, 'Role updated.');
	}

	async function removeMember(userId: string): Promise<void> {
		if (!confirm('Remove this member from the space?')) return;
		await act(async () => {
			const response = await fetch(`/api/v1/spaces/${spaceId}/members/${userId}`, {
				method: 'DELETE',
				credentials: 'include'
			});
			if (!response.ok) throw new Error(`Could not remove member (${response.status})`);
		}, 'Member removed.');
	}

	async function renameSpace(): Promise<void> {
		const name = prompt('Space name', space?.name ?? '');
		if (!name || name.trim() === space?.name) return;
		await act(async () => {
			const response = await fetch(`/api/v1/spaces/${spaceId}`, {
				method: 'PATCH',
				credentials: 'include',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify({ name: name.trim() })
			});
			if (!response.ok) throw new Error(`Could not rename space (${response.status})`);
		}, 'Space renamed.');
	}

	async function removeSpace(): Promise<void> {
		if (!space) return;
		if (!confirm(`Delete the space “${space.name}”? Boards stay available.`)) return;
		try {
			const response = await fetch(`/api/v1/spaces/${spaceId}`, {
				method: 'DELETE',
				credentials: 'include'
			});
			if (!response.ok) throw new Error(`Could not delete space (${response.status})`);
			await boards.load(true);
			await goto('/boards');
		} catch (err) {
			error = errorMessage(err);
		}
	}

	function moveActive(direction: -1 | 1): void {
		const list = space?.boards ?? [];
		if (list.length === 0) return;
		const index = Math.max(
			0,
			list.findIndex((board) => board.id === activeBoardId)
		);
		const next = Math.min(list.length - 1, Math.max(0, index + direction));
		activeBoardId = list[next].id;
		document.getElementById(`space-panel-${activeBoardId}`)?.scrollIntoView({
			behavior: 'smooth',
			inline: 'nearest',
			block: 'start'
		});
	}

	function handleKeydown(event: KeyboardEvent): void {
		if (spaceView !== 'board') return;
		const target = event.target as HTMLElement | null;
		if (target && /^(INPUT|TEXTAREA|SELECT)$/.test(target.tagName)) return;
		if (event.key === 'ArrowLeft') {
			event.preventDefault();
			moveActive(-1);
		} else if (event.key === 'ArrowRight') {
			event.preventDefault();
			moveActive(1);
		}
	}
</script>

<svelte:window onkeydown={handleKeydown} />

<svelte:head>
	<title>{space?.name ?? 'Space'} · LaCard</title>
</svelte:head>

<div class="space-page">
	{#if loading && !space}
		<div class="state"><Spinner /><span>Loading space…</span></div>
	{:else if error && !space}
		<div class="state error">
			<Icon name="alert" size={22} />
			<p>{error}</p>
			<a href="/boards">Back to boards</a>
		</div>
	{:else if space}
		<header class="space-head">
			<div class="title">
				<p class="eyebrow">Space</p>
				<h1>{space.name}</h1>
				<p class="meta">
					{space.boards?.length ?? 0} boards · {space.members?.length ?? 0} members
				</p>
			</div>
			<div class="head-actions">
				<button type="button" class="primary" onclick={() => (manageOpen = !manageOpen)}>
					<Icon name="settings" size={15} />
					{manageOpen ? 'Hide management' : 'Manage space'}
				</button>
				{#if owner}
					<button type="button" onclick={renameSpace}>Rename</button>
					<button type="button" class="danger" onclick={removeSpace}>Delete space</button>
				{/if}
			</div>
		</header>

		{#if error}<p class="error" role="alert">{error}</p>{/if}

		<div class="space-toolbar">
			<div class="view-tabs">
				<ObcTabRow
					tabs={viewTabs}
					selected={spaceView}
					onSelect={(id) => (spaceView = id as BoardViewMode)}
				/>
			</div>
			<SpaceChatPanel {spaceId} />
		</div>

		{#if manageOpen}
			<div class="overview-grid">
				<section class="panel">
					<header>
						<h2>Boards</h2>
					</header>
					{#if (space.boards ?? []).length === 0}
						<p class="empty">No boards yet.</p>
					{:else}
						<ul class="board-list">
							{#each space.boards ?? [] as board (board.id)}
								<li>
									<a href={`/b/${board.id}`}>
										<strong>{board.name}</strong>
										<small>{board.role}</small>
									</a>
									{#if manager}
										<button
											type="button"
											class="danger"
											disabled={busy}
											onclick={() => void removeBoard(board)}
										>
											Remove
										</button>
									{/if}
								</li>
							{/each}
						</ul>
					{/if}

					{#if manager}
						<form class="inline-form" onsubmit={createBoard}>
							<input
								bind:value={newBoardName}
								placeholder="New board name"
								aria-label="New board name"
								maxlength="100"
							/>
							<button type="submit" class="primary" disabled={busy || !newBoardName.trim()}>
								Create board
							</button>
						</form>
						{#if availableBoards.length > 0}
							<form class="inline-form" onsubmit={addExistingBoard}>
								<select bind:value={addExistingBoardId} aria-label="Board to add">
									<option value="">Add existing board…</option>
									{#each availableBoards as board (board.id)}
										<option value={board.id}>{board.name}</option>
									{/each}
								</select>
								<button type="submit" disabled={busy || !addExistingBoardId}>Add</button>
							</form>
						{/if}
					{/if}
				</section>

				<section class="panel">
					<header>
						<h2>Members</h2>
					</header>
					<ul class="member-list">
						{#each space.members ?? [] as member (member.user_id)}
							<li>
								<span>
									<strong>
										{member.display_name}
										{#if member.role === 'admin'}<span class="role-badge">admin</span>{/if}
									</strong>
									<small>{member.email} · {member.role}</small>
								</span>
								{#if owner && member.role !== 'owner'}
									<div class="member-actions">
										<select
											aria-label={`Role for ${member.display_name}`}
											value={member.role}
											disabled={busy}
											onchange={(event) =>
												void changeRole(member.user_id, event.currentTarget.value)}
										>
											<option value="member">Member</option>
											<option value="admin">Admin</option>
										</select>
										<button
											type="button"
											class="danger"
											disabled={busy}
											onclick={() => void removeMember(member.user_id)}
										>
											Remove
										</button>
									</div>
								{/if}
							</li>
						{/each}
					</ul>
					{#if owner}
						<form class="inline-form" onsubmit={addMember}>
							<input
								type="email"
								bind:value={addMemberEmail}
								placeholder="member@example.com"
								aria-label="Member email"
							/>
							<button type="submit" disabled={busy || !addMemberEmail.trim()}>Add member</button>
						</form>
					{/if}
				</section>
			</div>
		{/if}

		{#if spaceView === 'board'}
			{#if spaceBoards.length === 0}
				<p class="empty">No boards in this space yet.</p>
			{:else}
				<div class="mode-toolbar">
					<button type="button" aria-label="Previous board" onclick={() => moveActive(-1)}>
						<Icon name="chevronLeft" size={16} />
					</button>
					<span class="active-label">
						{spaceBoards.find((board) => board.id === activeBoardId)?.name ?? 'No boards'}
					</span>
					<button type="button" aria-label="Next board" onclick={() => moveActive(1)}>
						<Icon name="chevronRight" size={16} />
					</button>
				</div>
				<div class="panels">
					{#each spaceBoards as board (board.id)}
						<SpacePanel {board} active={board.id === activeBoardId} />
					{/each}
				</div>
			{/if}
		{:else if snapshotsLoading && Object.keys(snapshots).length === 0}
			<div class="state"><Spinner /><span>Loading boards…</span></div>
		{:else if snapshotsError}
			<p class="error" role="alert">{snapshotsError}</p>
		{:else if spaceBoards.length === 0}
			<p class="empty">No boards in this space yet.</p>
		{:else}
			<div class="space-view-body">
				<SpaceViews
					boards={spaceBoards}
					{snapshots}
					view={spaceView}
					onRefresh={() => loadSnapshots(spaceBoards)}
				/>
			</div>
		{/if}
	{/if}
</div>

<style>
	.space-page {
		display: flex;
		flex-direction: column;
		gap: 16px;
		height: 100%;
		min-width: 0;
		min-height: 0;
		overflow-x: hidden;
		padding: 22px 22px 26px;
	}

	.space-head {
		display: flex;
		align-items: flex-end;
		justify-content: space-between;
		gap: 16px;
		flex-wrap: wrap;
	}

	.eyebrow {
		margin: 0 0 3px;
		font-size: 0.66rem;
		font-weight: 600;
		letter-spacing: 0.16em;
		text-transform: uppercase;
		opacity: 0.45;
	}

	h1 {
		margin: 0;
		font-size: clamp(1.5rem, 3vw, 2.1rem);
		letter-spacing: -0.035em;
	}

	.meta {
		margin: 6px 0 0;
		font-size: 0.78rem;
		opacity: 0.55;
	}

	.head-actions {
		display: flex;
		gap: 6px;
		flex-wrap: wrap;
	}

	button,
	.inline-form input,
	.inline-form select,
	.member-actions select {
		min-height: 34px;
		padding: 5px 10px;
		border: 1px solid var(--lacard-border);
		border-radius: 8px;
		background: transparent;
		color: inherit;
		font-size: 0.77rem;
	}

	button:hover:not(:disabled) {
		background: var(--lacard-hover);
	}

	.primary {
		display: inline-flex;
		align-items: center;
		gap: 6px;
		border-color: transparent;
		background: var(--element-active-color);
		color: var(--container-backdrop-color);
		font-weight: 600;
	}

	.danger {
		color: var(--alert-error-color, #ff5630);
	}

	.overview-grid {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(300px, 1fr));
		gap: 14px;
	}

	.panel {
		display: flex;
		flex-direction: column;
		gap: 10px;
		padding: 16px;
		border: 1px solid var(--lacard-border);
		border-radius: 12px;
		background: var(--lacard-surface);
	}

	.panel h2 {
		margin: 0;
		font-size: 0.9rem;
	}

	.board-list,
	.member-list {
		display: flex;
		flex-direction: column;
		gap: 6px;
		margin: 0;
		padding: 0;
		list-style: none;
	}

	.board-list li,
	.member-list li {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 8px;
		padding: 8px;
		border: 1px solid var(--lacard-border);
		border-radius: 8px;
	}

	.board-list a,
	.member-list span {
		display: flex;
		flex-direction: column;
		gap: 2px;
		min-width: 0;
		color: inherit;
		text-decoration: none;
		font-size: 0.78rem;
	}

	.board-list small,
	.member-list small {
		font-size: 0.68rem;
		opacity: 0.55;
	}

	.member-actions {
		display: flex;
		align-items: center;
		gap: 6px;
		flex-shrink: 0;
	}

	.role-badge {
		display: inline-block;
		margin-left: 4px;
		padding: 1px 6px;
		border-radius: 999px;
		background: color-mix(in srgb, var(--element-active-color) 22%, transparent);
		color: inherit;
		font-size: 0.6rem;
		font-weight: 700;
		letter-spacing: 0.04em;
		text-transform: uppercase;
		vertical-align: middle;
	}

	.inline-form {
		display: flex;
		gap: 6px;
		flex-wrap: wrap;
	}

	.inline-form input,
	.inline-form select {
		flex: 1;
		min-width: 130px;
	}

	.mode-toolbar {
		display: flex;
		align-items: center;
		gap: 10px;
	}

	.mode-toolbar button {
		display: inline-grid;
		place-items: center;
		width: 34px;
		padding: 0;
	}

	.active-label {
		font-size: 0.8rem;
		font-weight: 600;
	}

	.space-toolbar {
		display: flex;
		align-items: center;
		gap: 10px;
	}

	.view-tabs {
		flex: 1;
		min-width: 0;
		overflow-x: auto;
		padding-bottom: 2px;
	}

	.panels {
		display: flex;
		flex-direction: column;
		gap: 12px;
		align-items: stretch;
		min-width: 0;
		max-width: 100%;
		overflow-x: hidden;
		padding-bottom: 8px;
	}

	.panels :global(.space-panel) {
		min-width: 0;
		max-width: none;
		width: 100%;
		max-height: none;
	}

	.space-view-body {
		min-width: 0;
		min-height: 0;
		max-width: 100%;
		overflow: auto;
	}

	.empty {
		margin: 0;
		font-size: 0.78rem;
		opacity: 0.6;
	}

	.error {
		margin: 0;
		padding: 10px 12px;
		border: 1px solid color-mix(in srgb, var(--alert-error-color, #ff5630) 45%, transparent);
		border-radius: 8px;
		font-size: 0.8rem;
	}

	.state {
		display: flex;
		flex-direction: column;
		align-items: center;
		justify-content: center;
		gap: 8px;
		min-height: 50vh;
		font-size: 0.82rem;
		opacity: 0.7;
	}

	@media (max-width: 640px) {
		.space-page {
			padding: 16px;
		}
	}
</style>
