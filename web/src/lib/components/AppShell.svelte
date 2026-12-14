<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { errorMessage } from '$lib/api/client';
	import { SOURCE_URL } from '$lib/app';
	import type { Board } from '$lib/api/types';
	import { boards } from '$lib/stores/boards.svelte';
	import { session } from '$lib/stores/session.svelte';
	import { theme, type Theme } from '$lib/stores/theme.svelte';
	import { toasts } from '$lib/stores/toast.svelte';
	import { dndzone, TRIGGERS, type DndEvent } from 'svelte-dnd-action';
	import { onMount, tick } from 'svelte';
	import type { Snippet } from 'svelte';

	import Avatar from './Avatar.svelte';
	import Icon from './Icon.svelte';
	import NotificationBell from './NotificationBell.svelte';

	let { children }: { children: Snippet } = $props();

	const SIDEBAR_KEY = 'lacard-sidebar-collapsed';
	let sidebarOpen = $state(false);
	let collapsed = $state(false);
	let creating = $state(false);
	let newName = $state('');
	let newInput: HTMLInputElement | undefined = $state();
	let editingId = $state<string | null>(null);
	let editName = $state('');
	let renameInput: HTMLInputElement | undefined = $state();
	/** Local copy because svelte-dnd-action owns the reordered array. */
	let sidebarItems = $state<Board[]>([]);
	let syncedItems: Board[] | null = null;

	const activeBoard = $derived(boards.items.find((board) => board.id === page.params.boardId));
	const displayName = $derived(session.user?.display_name ?? 'Account');

	onMount(() => {
		try {
			collapsed = localStorage.getItem(SIDEBAR_KEY) === '1';
		} catch {
			collapsed = false;
		}
	});

	$effect(() => {
		const next = boards.items;
		if (next === syncedItems) return;
		syncedItems = next;
		sidebarItems = next;
	});

	function handleConsider(event: CustomEvent<DndEvent<Board>>): void {
		sidebarItems = event.detail.items;
		if (event.detail.info.trigger === TRIGGERS.DRAG_STARTED) return;
	}

	function handleFinalize(event: CustomEvent<DndEvent<Board>>): void {
		sidebarItems = event.detail.items;
		if (event.detail.info.trigger === TRIGGERS.DROPPED_OUTSIDE_OF_ANY) return;
		const ids = sidebarItems.map((board) => board.id);
		if (ids.join() === boards.items.map((board) => board.id).join()) return;
		void boards.reorder(ids).catch((err) => {
			sidebarItems = boards.items;
			toasts.push(errorMessage(err), 'error');
		});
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
			<span class="brand-mark" aria-hidden="true">L</span>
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

		<details class="user-menu">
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

			<nav
				class="boards"
				aria-label="Boards"
				use:dndzone={{
					items: sidebarItems,
					type: 'board',
					flipDurationMs: 120,
					dropTargetStyle: {},
					dropTargetClasses: ['dnd-drop-target'],
					dragDisabled: editingId !== null
				}}
				onconsider={handleConsider}
				onfinalize={handleFinalize}
			>
				{#each sidebarItems as board (board.id)}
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
							>
								<span class="board-mark" aria-hidden="true">
									<span class="board-initials">{boardInitials(board.name)}</span>
								</span>
								<span class="board-name">{board.name}</span>
								{#if board.role === 'owner'}<span class="owner" title="Owner">owner</span>{/if}
							</a>
							{#if board.role === 'owner'}
								<button
									type="button"
									class="board-rename"
									aria-label={`Rename ${board.name}`}
									title="Rename board"
									onclick={() => void startRename(board)}
								>
									<Icon name="edit" size={13} />
								</button>
							{/if}
						</div>
					{/if}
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
		background: color-mix(in srgb, var(--container-section-color) 45%, transparent);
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

	.board-rename {
		opacity: 0;
		display: inline-grid;
		place-items: center;
		width: 26px;
		height: 26px;
		padding: 0;
		border: 0;
		border-radius: 6px;
		background: transparent;
		color: inherit;
		flex: none;
		transition: opacity 120ms ease;
	}

	.board-row:hover .board-rename,
	.board-row:focus-within .board-rename {
		opacity: 0.6;
	}

	.board-rename:hover,
	.board-rename:focus-visible {
		opacity: 1;
		background: var(--lacard-hover);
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

	.body.collapsed .board-rename {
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
		font-size: 0.84rem;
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
	}

	.owner {
		font-size: 0.62rem;
		text-transform: uppercase;
		letter-spacing: 0.08em;
		opacity: 0.45;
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
