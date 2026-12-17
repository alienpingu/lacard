<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { errorMessage } from '$lib/api/client';
	import { SOURCE_URL } from '$lib/app';
	import type { Board } from '$lib/api/types';
	import { clickOutside } from '$lib/actions/clickOutside';
	import { boards } from '$lib/stores/boards.svelte';
	import { session } from '$lib/stores/session.svelte';
	import { theme, type Theme } from '$lib/stores/theme.svelte';
	import { toasts } from '$lib/stores/toast.svelte';
	import { onMount, tick } from 'svelte';
	import type { Snippet } from 'svelte';

	import Avatar from './Avatar.svelte';
	import CopyBoardDialog from './CopyBoardDialog.svelte';
	import Icon from './Icon.svelte';
	import NotificationBell from './NotificationBell.svelte';
	import ObcBoardMenu from './openbridge/ObcBoardMenu.svelte';
	import ObcSpaceAccordion from './openbridge/ObcSpaceAccordion.svelte';

	let { children }: { children: Snippet } = $props();

	const SIDEBAR_KEY = 'lacard-sidebar-collapsed';
	let sidebarOpen = $state(false);
	let collapsed = $state(false);
	let creating = $state(false);
	let newName = $state('');
	let newInput: HTMLInputElement | undefined = $state();
	let creatingSpace = $state(false);
	let newSpaceName = $state('');
	let newSpaceInput: HTMLInputElement | undefined = $state();
	let editingId = $state<string | null>(null);
	let editName = $state('');
	let renameInput: HTMLInputElement | undefined = $state();
	let copyBoard = $state<Board | null>(null);
	let userMenuOpen = $state(false);
	let userMenuElement: HTMLDetailsElement | undefined = $state();
	const activeBoard = $derived(boards.items.find((board) => board.id === page.params.boardId));
	const displayName = $derived(session.user?.display_name ?? 'Account');
	const ungroupedBoards = $derived(boards.items.filter((board) => !board.space_id));

	function boardsInSpace(spaceId: string): Board[] {
		return boards.items.filter((board) => board.space_id === spaceId);
	}

	onMount(() => {
		try {
			collapsed = localStorage.getItem(SIDEBAR_KEY) === '1';
		} catch {
			collapsed = false;
		}
	});

	async function startCreateSpace(): Promise<void> {
		if (collapsed) setCollapsed(false);
		creatingSpace = true;
		await tick();
		newSpaceInput?.focus();
	}

	async function createSpace(event: SubmitEvent): Promise<void> {
		event.preventDefault();
		const name = newSpaceName.trim();
		if (!name) return;
		try {
			const space = await boards.createSpace(name);
			newSpaceName = '';
			creatingSpace = false;
			sidebarOpen = false;
			await goto(`/s/${space.id}`);
		} catch (err) {
			toasts.push(errorMessage(err), 'error');
		}
	}

	async function moveBoard(board: Board, direction: -1 | 1, group: Board[]): Promise<void> {
		const index = group.findIndex((item) => item.id === board.id);
		const target = index + direction;
		if (index < 0 || target < 0 || target >= group.length) return;
		const reordered = [...group];
		[reordered[index], reordered[target]] = [reordered[target], reordered[index]];
		const groupIds = new Set(group.map((item) => item.id));
		const queue = [...reordered];
		const nextIds = boards.items.map((item) =>
			groupIds.has(item.id) ? queue.shift()!.id : item.id
		);
		try {
			await boards.reorder(nextIds);
		} catch (err) {
			toasts.push(errorMessage(err), 'error');
		}
	}

	function handleBoardKeydown(event: KeyboardEvent, board: Board, group: Board[]): void {
		if (!event.altKey || (event.key !== 'ArrowUp' && event.key !== 'ArrowDown')) return;
		event.preventDefault();
		void moveBoard(board, event.key === 'ArrowUp' ? -1 : 1, group);
	}

	function boardMenuOptions(board: Board, index: number, group: Board[]) {
		const options: { value: string; label: string }[] = [];
		if (board.role === 'owner') options.push({ value: 'copy', label: 'Copy board' });
		if (board.role === 'owner') options.push({ value: 'rename', label: 'Rename' });
		if (index > 0) options.push({ value: 'move-up', label: '↑ Move up' });
		if (index < group.length - 1) options.push({ value: 'move-down', label: '↓ Move down' });
		if (board.role === 'owner') options.push({ value: 'delete', label: 'Delete' });
		return options;
	}

	function handleBoardAction(board: Board, value: string, group: Board[]): void {
		switch (value) {
			case 'copy':
				copyBoard = board;
				break;
			case 'rename':
				void startRename(board);
				break;
			case 'move-up':
				void moveBoard(board, -1, group);
				break;
			case 'move-down':
				void moveBoard(board, 1, group);
				break;
			case 'delete':
				void deleteBoard(board);
				break;
		}
	}

	function closeUserMenu(): void {
		if (userMenuElement) userMenuElement.open = false;
		userMenuOpen = false;
	}

	function handleShellKeydown(event: KeyboardEvent): void {
		if (event.key !== 'Escape') return;
		if (userMenuOpen || userMenuElement?.open) {
			closeUserMenu();
			return;
		}
		if (sidebarOpen) sidebarOpen = false;
	}

	async function deleteBoard(board: Board): Promise<void> {
		if (!confirm(`Delete the board “${board.name}” and all its cards? This cannot be undone.`))
			return;
		try {
			await boards.remove(board.id);
			if (page.params.boardId === board.id) await goto('/boards');
		} catch (err) {
			toasts.push(errorMessage(err), 'error');
		}
	}

	function setCollapsed(value: boolean): void {
		collapsed = value;
		try {
			localStorage.setItem(SIDEBAR_KEY, value ? '1' : '0');
		} catch {
			// Storage can be unavailable in private mode.
		}
	}

	function toggleSidebar(): void {
		if (!collapsed) {
			creating = false;
			newName = '';
		}
		setCollapsed(!collapsed);
	}

	async function startCreate(): Promise<void> {
		if (collapsed) setCollapsed(false);
		creating = true;
		await tick();
		newInput?.focus();
	}

	function boardInitials(name: string): string {
		const words = name.trim().split(/\s+/).filter(Boolean);
		if (words.length === 0) return '?';
		if (words.length === 1) return words[0].slice(0, 2).toUpperCase();
		return `${words[0][0]}${words[1][0]}`.toUpperCase();
	}

	async function createBoard(event: SubmitEvent): Promise<void> {
		event.preventDefault();
		const name = newName.trim();
		if (!name) return;
		try {
			const board = await boards.create(name);
			newName = '';
			creating = false;
			sidebarOpen = false;
			await goto(`/b/${board.id}`);
		} catch (err) {
			toasts.push(errorMessage(err), 'error');
		}
	}

	async function startRename(board: { id: string; name: string }): Promise<void> {
		editingId = board.id;
		editName = board.name;
		await tick();
		renameInput?.focus();
		renameInput?.select();
	}

	function cancelRename(): void {
		editingId = null;
		editName = '';
	}

	async function saveRename(): Promise<void> {
		const id = editingId;
		const name = editName.trim();
		if (!id) return;
		if (!name) {
			toasts.push('A board name is required', 'error');
			return;
		}
		try {
			await boards.update(id, name);
			cancelRename();
		} catch (err) {
			toasts.push(errorMessage(err), 'error');
		}
	}

	async function signOut(): Promise<void> {
		await session.logout();
		await goto('/login');
	}

	function changeTheme(event: Event): void {
		theme.set((event.currentTarget as HTMLSelectElement).value as Theme);
	}
</script>

{#snippet boardRow(board: Board, index: number, group: Board[])}
	{#if editingId === board.id}
		<form
			class="board-row editing"
			onsubmit={(event) => {
				event.preventDefault();
				void saveRename();
			}}
		>
			<input
				bind:this={renameInput}
				bind:value={editName}
				maxlength="100"
				aria-label={`Rename ${board.name}`}
				onblur={() => void saveRename()}
				onkeydown={(event) => {
					if (event.key === 'Escape') cancelRename();
				}}
			/>
		</form>
	{:else}
		<div class="board-row">
			<a
				class="board-link"
				class:active={board.id === page.params.boardId}
				href={`/b/${board.id}`}
				title={board.name}
				aria-label={board.name}
				aria-current={board.id === page.params.boardId ? 'page' : undefined}
				onclick={() => (sidebarOpen = false)}
				onkeydown={(event) => handleBoardKeydown(event, board, group)}
			>
				<span class="board-mark" aria-hidden="true">
					<span class="board-initials">{boardInitials(board.name)}</span>
				</span>
				<span class="board-name">{board.name}</span>
				{#if board.role === 'owner'}<span class="owner" title="Owner">owner</span>{/if}
			</a>
			<ObcBoardMenu
				boardName={board.name}
				options={boardMenuOptions(board, index, group)}
				onselect={(value: string) => handleBoardAction(board, value, group)}
			/>
		</div>
	{/if}
{/snippet}

<svelte:window onkeydown={handleShellKeydown} />

{#if copyBoard}
	<CopyBoardDialog board={copyBoard} onclose={() => (copyBoard = null)} />
{/if}

<div class="shell">
	<header class="topbar">
		<button
			type="button"
			class="icon-button menu-button"
			aria-label="Toggle navigation"
			onclick={() => (sidebarOpen = !sidebarOpen)}
		>
			<Icon name="menu" />
		</button>

		<button
			type="button"
			class="icon-button sidebar-toggle"
			aria-label={collapsed ? 'Expand sidebar' : 'Collapse sidebar'}
			aria-expanded={!collapsed}
			onclick={toggleSidebar}
		>
			<Icon name={collapsed ? 'chevronRight' : 'chevronLeft'} size={17} />
		</button>

		<a class="brand" href="/boards">
			<img class="brand-mark" src="/brand/lacard-logo.png" alt="" width="30" height="30" />
			<span>LaCard</span>
		</a>

		{#if activeBoard}
			<span class="crumb">/ {activeBoard.name}</span>
		{/if}

		<div class="spacer"></div>

		<NotificationBell />

		<a class="top-link" href="/messages">
			<Icon name="comment" size={16} />
			<span>Messages</span>
		</a>

		<a class="top-link" href="/my">
			<Icon name="calendar" size={16} />
			<span>My cards</span>
		</a>

		<details
			class="user-menu"
			bind:this={userMenuElement}
			bind:open={userMenuOpen}
			use:clickOutside={closeUserMenu}
		>
			<summary>
				<Avatar name={displayName} size={30} title={session.user?.email ?? ''} />
				<span class="user-name">{displayName}</span>
				<Icon name="chevron" size={14} />
			</summary>
			<div class="user-panel">
				<div class="user-email">{session.user?.email}</div>
				<label class="theme-field">
					<span>Theme</span>
					<select value={theme.value} onchange={changeTheme}>
						{#each theme.groups as group (group.label)}
							<optgroup label={group.label}>
								{#each group.options as option (option)}
									<option value={option}>{theme.label(option)}</option>
								{/each}
							</optgroup>
						{/each}
					</select>
				</label>
				{#if session.user?.is_admin}<a class="panel-link" href="/admin">Admin</a>{/if}
				<a class="panel-link" href="/settings">Settings</a>
				<a class="panel-link" href={SOURCE_URL} rel="external noreferrer">Source code</a>
				<button type="button" class="panel-link danger" onclick={signOut}>Sign out</button>
			</div>
		</details>
	</header>

	<div class="body" class:collapsed>
		<aside class="sidebar" class:open={sidebarOpen}>
			<div class="sidebar-top">
				<span class="label">Boards</span>
				<button
					type="button"
					class="icon-button small"
					aria-label="New board"
					title="New board"
					onclick={startCreate}
				>
					<Icon name="plus" size={16} />
				</button>
			</div>

			{#if creating}
				<form class="new-board" onsubmit={createBoard}>
					<input
						bind:this={newInput}
						bind:value={newName}
						placeholder="Board name"
						maxlength="100"
					/>
					<div class="new-actions">
						<button type="submit" class="primary">Create</button>
						<button
							type="button"
							onclick={() => {
								creating = false;
								newName = '';
							}}
						>
							Cancel
						</button>
					</div>
				</form>
			{/if}

			<nav class="boards" aria-label="Boards">
				{#if creatingSpace}
					<form class="new-board" onsubmit={createSpace}>
						<input
							bind:this={newSpaceInput}
							bind:value={newSpaceName}
							placeholder="Space name"
							maxlength="100"
						/>
						<div class="new-actions">
							<button type="submit" class="primary">Create</button>
							<button
								type="button"
								onclick={() => {
									creatingSpace = false;
									newSpaceName = '';
								}}
							>
								Cancel
							</button>
						</div>
					</form>
				{/if}

				{#if boards.spaces.length > 0}
					<div class="sidebar-top spaces-head">
						<span class="label">Spaces</span>
						<button
							type="button"
							class="icon-button small"
							aria-label="New space"
							title="New space"
							onclick={startCreateSpace}
						>
							<Icon name="plus" size={15} />
						</button>
					</div>
				{:else}
					<button type="button" class="new-space-link" onclick={startCreateSpace}>
						<Icon name="plus" size={13} /> New space
					</button>
				{/if}

				{#each boards.spaces as space (space.id)}
					{@const group = boardsInSpace(space.id)}
					<div class="space-group">
						<ObcSpaceAccordion title={`${space.name} · ${group.length}`}>
							<a class="space-link" href={`/s/${space.id}`} onclick={() => (sidebarOpen = false)}>
								<span class="space-name">Open space</span>
								<span class="space-count" aria-hidden="true">↗</span>
							</a>
							{#each group as board, index (board.id)}
								{@render boardRow(board, index, group)}
							{/each}
						</ObcSpaceAccordion>
					</div>
				{/each}

				<div class="boards-head">
					<span class="label">Boards</span>
				</div>
				{#each ungroupedBoards as board, index (board.id)}
					{@render boardRow(board, index, ungroupedBoards)}
				{/each}
				{#if boards.items.length === 0 && !boards.loading}
					<p class="muted">No boards yet. Create one to start.</p>
				{/if}
			</nav>

			<div class="sidebar-foot">
				<a
					class="nav-link"
					class:active={page.url.pathname === '/my'}
					href="/my"
					title="My cards"
					aria-label="My cards"
					onclick={() => (sidebarOpen = false)}
				>
					<Icon name="calendar" size={16} /> <span class="nav-label">My cards</span>
				</a>
				<a
					class="nav-link"
					class:active={page.url.pathname === '/settings'}
					href="/settings"
					title="Settings"
					aria-label="Settings"
					onclick={() => (sidebarOpen = false)}
				>
					<Icon name="settings" size={16} /> <span class="nav-label">Settings</span>
				</a>
			</div>
		</aside>

		{#if sidebarOpen}
			<button
				type="button"
				class="scrim"
				aria-label="Close navigation"
				onclick={() => (sidebarOpen = false)}
			></button>
		{/if}

		<main class="main">{@render children()}</main>
	</div>
</div>

<style>
	.shell {
		display: grid;
		grid-template-rows: var(--lacard-topbar) 1fr;
		height: 100dvh;
		overflow: hidden;
	}

	.topbar {
		display: flex;
		align-items: center;
		gap: 12px;
		padding: 0 16px;
		border-bottom: 1px solid var(--lacard-border);
		background: color-mix(in srgb, var(--container-section-color) 72%, transparent);
		backdrop-filter: blur(8px);
		z-index: 20;
	}

	.brand {
		display: inline-flex;
		align-items: center;
		gap: 9px;
		font-weight: 600;
		letter-spacing: -0.02em;
		text-decoration: none;
		white-space: nowrap;
	}

	.brand-mark {
		display: inline-grid;
		place-items: center;
		object-fit: contain;
		border-radius: 8px;
		background: #fff;
		width: 27px;
		height: 27px;
		border-radius: 8px;
		background: var(--element-active-color);
		color: var(--container-backdrop-color);
		font-size: 0.85rem;
		font-weight: 700;
	}

	.crumb {
		max-width: 30vw;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
		font-size: 0.85rem;
		opacity: 0.55;
	}

	.spacer {
		flex: 1;
	}

	.icon-button {
		display: inline-grid;
		place-items: center;
		width: 36px;
		height: 36px;
		border: 1px solid transparent;
		border-radius: 8px;
		background: transparent;
		color: inherit;
	}

	.icon-button:hover {
		background: var(--lacard-hover);
		border-color: var(--lacard-border);
	}

	.icon-button.small {
		width: 28px;
		height: 28px;
	}

	.menu-button {
		display: none;
	}

	.top-link {
		display: inline-flex;
		align-items: center;
		gap: 6px;
		padding: 7px 10px;
		border-radius: 8px;
		font-size: 0.82rem;
		text-decoration: none;
		opacity: 0.8;
	}

	.top-link:hover {
		background: var(--lacard-hover);
		opacity: 1;
	}

	.user-menu {
		position: relative;
	}

	.user-menu summary {
		display: flex;
		align-items: center;
		gap: 8px;
		padding: 4px 6px;
		border-radius: 8px;
		cursor: pointer;
		list-style: none;
	}

	.user-menu summary::-webkit-details-marker {
		display: none;
	}

	.user-menu summary:hover {
		background: var(--lacard-hover);
	}

	.user-name {
		font-size: 0.82rem;
		max-width: 120px;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}

	.user-panel {
		position: absolute;
		top: calc(100% + 8px);
		right: 0;
		z-index: 40;
		width: 250px;
		padding: 12px;
		border: 1px solid var(--lacard-border-strong);
		border-radius: 12px;
		background: var(--container-section-color);
		box-shadow: 0 18px 48px rgb(0 0 0 / 32%);
		display: flex;
		flex-direction: column;
		gap: 4px;
	}

	.user-email {
		padding: 4px 6px 10px;
		font-size: 0.78rem;
		opacity: 0.55;
		overflow: hidden;
		text-overflow: ellipsis;
	}

	.theme-field {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 10px;
		padding: 6px;
		font-size: 0.8rem;
	}

	.theme-field select {
		padding: 5px 8px;
		text-transform: capitalize;
	}

	.panel-link {
		display: block;
		width: 100%;
		padding: 8px;
		border: 0;
		border-radius: 7px;
		background: transparent;
		color: inherit;
		font-size: 0.82rem;
		text-align: left;
		text-decoration: none;
	}

	.panel-link:hover {
		background: var(--lacard-hover);
	}

	.panel-link.danger {
		color: var(--alert-error-color, #ff5630);
	}

	.body {
		display: grid;
		grid-template-columns: var(--lacard-sidebar) minmax(0, 1fr);
		min-height: 0;
		transition: grid-template-columns 160ms ease;
	}

	.body.collapsed {
		grid-template-columns: 64px minmax(0, 1fr);
	}

	.sidebar-toggle {
		flex: none;
	}

	@media (min-width: 821px) {
		.body.collapsed .sidebar {
			align-items: center;
			gap: 8px;
			padding: 10px 8px;
		}

		.body.collapsed .sidebar-top {
			justify-content: center;
			padding: 0;
		}

		.body.collapsed .sidebar .label,
		.body.collapsed .board-name,
		.body.collapsed .owner,
		.body.collapsed .nav-label,
		.body.collapsed .muted,
		.body.collapsed .new-board {
			display: none;
		}

		.body.collapsed .boards,
		.body.collapsed .sidebar-foot {
			align-items: center;
			width: 100%;
		}

		.body.collapsed .board-link,
		.body.collapsed .nav-link {
			justify-content: center;
			width: 42px;
			padding: 7px;
		}

		.body.collapsed .board-mark {
			display: grid;
			place-items: center;
			width: 26px;
			height: 26px;
			border-radius: 7px;
			background: color-mix(in srgb, currentColor 12%, transparent);
			font-size: 0.64rem;
			font-weight: 700;
			letter-spacing: 0.01em;
			opacity: 1;
		}
	}

	.sidebar {
		display: flex;
		flex-direction: column;
		gap: 12px;
		min-height: 0;
		padding: 16px 12px;
		border-right: 1px solid var(--lacard-border);
		background: color-mix(in srgb, var(--container-section-color) 82%, transparent);
	}

	.sidebar-top {
		display: flex;
		align-items: center;
		justify-content: space-between;
		padding: 0 6px;
	}

	.label {
		font-size: 0.68rem;
		font-weight: 600;
		letter-spacing: 0.14em;
		text-transform: uppercase;
		opacity: 0.5;
	}

	.new-board {
		display: flex;
		flex-direction: column;
		gap: 7px;
		padding: 8px;
		border: 1px solid var(--lacard-border);
		border-radius: 10px;
	}

	.new-board input {
		width: 100%;
	}

	.new-actions {
		display: flex;
		gap: 6px;
	}

	.new-actions button {
		flex: 1;
		min-height: 30px;
		padding: 4px 8px;
		border: 1px solid var(--lacard-border);
		border-radius: 7px;
		background: transparent;
		color: inherit;
		font-size: 0.75rem;
	}

	.new-actions .primary {
		background: var(--element-active-color);
		color: var(--container-backdrop-color);
		border-color: transparent;
	}

	.boards {
		display: flex;
		flex-direction: column;
		gap: 2px;
		overflow-y: auto;
		min-height: 0;
	}

	.spaces-head,
	.boards-head {
		padding: 4px 6px 2px;
	}

	.new-space-link {
		display: inline-flex;
		align-items: center;
		gap: 5px;
		padding: 5px 7px;
		border: 0;
		border-radius: 7px;
		background: transparent;
		color: inherit;
		font-size: 0.72rem;
		opacity: 0.7;
		text-align: left;
	}

	.new-space-link:hover {
		background: var(--lacard-hover);
		opacity: 1;
	}

	.space-group {
		display: flex;
		flex-direction: column;
		gap: 2px;
		margin-bottom: 6px;
	}

	.space-link {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 8px;
		flex: 1;
		min-width: 0;
		padding: 5px 7px;
		border-radius: 7px;
		color: inherit;
		font-size: 0.72rem;
		font-weight: 600;
		letter-spacing: 0.04em;
		text-decoration: none;
		opacity: 0.62;
	}

	.space-link:hover {
		background: var(--lacard-hover);
		opacity: 1;
	}

	.space-name {
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}

	.space-count {
		font-size: 0.65rem;
		opacity: 0.6;
	}

	.board-row {
		display: flex;
		align-items: center;
		gap: 2px;
		min-width: 0;
		border-radius: 8px;
	}

	.boards :global(.dnd-drop-target) {
		box-shadow: inset 0 2px 0 var(--element-active-color);
	}

	.board-row .board-link {
		flex: 1;
		min-width: 0;
	}

	.board-row.editing {
		padding: 2px 4px;
		border: 1px solid var(--lacard-border-strong);
	}

	.board-row.editing input {
		width: 100%;
		min-width: 0;
		padding: 5px 7px;
		border: 0;
		background: transparent;
		color: inherit;
		font: inherit;
	}

	:global(.body.collapsed .board-menu) {
		display: none;
	}

	.board-link,
	.nav-link {
		display: flex;
		align-items: center;
		gap: 9px;
		padding: 8px 9px;
		border-radius: 8px;
		color: inherit;
		font-size: 0.9rem;
		font-weight: 500;
		text-decoration: none;
	}

	.board-link:hover,
	.nav-link:hover {
		background: var(--lacard-hover);
	}

	.board-link.active,
	.nav-link.active {
		background: color-mix(in srgb, var(--element-active-color) 12%, transparent);
		font-weight: 600;
	}

	.board-mark {
		width: 8px;
		height: 8px;
		border-radius: 2px;
		background: currentColor;
		opacity: 0.45;
		flex: none;
	}

	.board-link.active .board-mark {
		opacity: 1;
	}

	.board-initials {
		display: none;
	}

	@media (min-width: 821px) {
		.body.collapsed .board-initials {
			display: block;
		}
	}

	.board-name {
		flex: 1;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
		color: currentColor;
		opacity: 1;
	}

	.board-link.active .board-name {
		font-weight: 650;
	}

	.owner {
		font-size: 0.62rem;
		text-transform: uppercase;
		letter-spacing: 0.08em;
		opacity: 0.65;
	}

	.muted {
		padding: 8px;
		font-size: 0.78rem;
		opacity: 0.5;
	}

	.sidebar-foot {
		display: flex;
		flex-direction: column;
		gap: 2px;
		margin-top: auto;
		padding-top: 10px;
		border-top: 1px solid var(--lacard-border);
	}

	.main {
		min-width: 0;
		min-height: 0;
		overflow: auto;
	}

	.scrim {
		display: none;
	}

	@media (max-width: 820px) {
		.menu-button {
			display: inline-grid;
		}

		.sidebar-toggle {
			display: none;
		}

		.body.collapsed {
			grid-template-columns: minmax(0, 1fr);
		}

		.body.collapsed .sidebar {
			display: flex;
		}

		.user-name,
		.crumb {
			display: none;
		}

		.body {
			grid-template-columns: minmax(0, 1fr);
		}

		.sidebar {
			position: fixed;
			z-index: 30;
			top: var(--lacard-topbar);
			bottom: 0;
			left: 0;
			width: min(300px, 84vw);
			background: var(--container-section-color);
			transform: translateX(-104%);
			transition: transform 180ms ease;
			box-shadow: 18px 0 48px rgb(0 0 0 / 30%);
		}

		.sidebar.open {
			transform: translateX(0);
		}

		.scrim {
			display: block;
			position: fixed;
			z-index: 25;
			inset: var(--lacard-topbar) 0 0;
			border: 0;
			background: rgb(0 0 0 / 45%);
		}
	}

	@media (prefers-reduced-motion: reduce) {
		.sidebar {
			transition: none;
		}
	}
</style>
