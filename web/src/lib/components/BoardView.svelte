<script lang="ts">
	import { getContext, tick } from 'svelte';
	import { goto } from '$app/navigation';

	import { errorMessage } from '$lib/api/client';
	import type { Member } from '$lib/api/types';
	import { session } from '$lib/stores/session.svelte';
	import { boards } from '$lib/stores/boards.svelte';
	import { toasts } from '$lib/stores/toast.svelte';
	import type { BoardStore, BoardViewMode } from '$lib/stores/board.svelte';
	import { boardMenuOptions } from '$lib/utils/boardMenu';
	import { formatEstimate } from '$lib/utils/date';
	import {
		countCards,
		filterColumns,
		hasActiveFilters,
		noFilters,
		type DueFilter
	} from '$lib/utils/tree';

	import AvatarProfile from './AvatarProfile.svelte';
	import BoardCalendar from './BoardCalendar.svelte';
	import BoardColumn from './BoardColumn.svelte';
	import BoardMembersMenu from './BoardMembersMenu.svelte';
	import BoardShare from './BoardShare.svelte';
	import BoardStats from './BoardStats.svelte';
	import ChatPanel from './ChatPanel.svelte';
	import CopyBoardDialog from './CopyBoardDialog.svelte';
	import CursorLayer from './CursorLayer.svelte';
	import Icon from './Icon.svelte';
	import ObcBoardMenu from './openbridge/ObcBoardMenu.svelte';
	import ObcTabRow from './openbridge/ObcTabRow.svelte';
	import PointsCapsPanel from './PointsCapsPanel.svelte';
	import TagManager from './TagManager.svelte';
	import TemplateManager from './TemplateManager.svelte';

	const store = getContext<BoardStore>('board');

	let addingColumn = $state(false);
	let columnTitle = $state('');
	let columnInput: HTMLInputElement | undefined = $state();

	const dueFilters: { value: DueFilter; label: string }[] = [
		{ value: 'all', label: 'All' },
		{ value: 'overdue', label: 'Overdue' },
		{ value: 'today', label: 'Today' },
		{ value: 'week', label: 'This week' }
	];

	const viewTabs = [
		{ id: 'board', title: 'Board' },
		{ id: 'calendar', title: 'Calendar' },
		{ id: 'stats', title: 'Statistics' }
	];
	const filters = $derived(store.filters);
	const mine = $derived(filters.assignee !== '' && filters.assignee === session.user?.id);
	const visibleColumns = $derived(filterColumns(store.columns, filters));

	const filtering = $derived(hasActiveFilters(filters));
	const totalCards = $derived(countCards(store.columns));
	const view = $derived(store.view);
	const menuOptions = $derived(
		boardMenuOptions({
			owner: store.board?.role === 'owner',
			showArchived: store.showArchived,
			subcardsCollapsed: store.subcardsCollapsed
		})
	);

	let renaming = $state(false);
	let boardNameDraft = $state('');
	let boardNameInput: HTMLInputElement | undefined = $state();
	let meetOpen = $state(false);
	let meetDraft = $state('');
	let meetSaving = $state(false);
	let issueOpen = $state(false);
	let issueDraft = $state('');
	let issueSaving = $state(false);
	let copyOpen = $state(false);
	let importInput: HTMLInputElement | undefined = $state();
	let importFormat = $state<'json' | 'csv'>('json');
	let dataBusy = $state(false);
	let dataStatus = $state<string | null>(null);
	let removingMemberId = $state<string | null>(null);

	function canRemoveMember(member: Member): boolean {
		return (
			store.board?.role === 'owner' &&
			member.role !== 'owner' &&
			member.user_id !== session.user?.id
		);
	}

	async function requestRemoveMember(member: Member): Promise<void> {
		if (!canRemoveMember(member) || removingMemberId) return;
		const boardName = store.board?.name ?? 'this board';
		if (!confirm(`Remove ${member.display_name} from “${boardName}”?`)) return;
		removingMemberId = member.user_id;
		try {
			await store.removeMember(member.user_id);
			toasts.push(`${member.display_name} removed from the board.`, 'success');
		} catch (err) {
			toasts.push(errorMessage(err), 'error');
		} finally {
			removingMemberId = null;
		}
	}

	async function startBoardRename(): Promise<void> {
		boardNameDraft = store.board?.name ?? '';
		renaming = true;
		await tick();
		boardNameInput?.focus();
		boardNameInput?.select();
	}

	function cancelBoardRename(): void {
		renaming = false;
		boardNameDraft = '';
	}

	function startMeetEdit(): void {
		meetDraft = store.board?.meet_url ?? '';
		meetOpen = !meetOpen;
	}

	async function saveMeet(event: SubmitEvent): Promise<void> {
		event.preventDefault();
		if (meetSaving) return;
		meetSaving = true;
		try {
			await store.setMeetURL(meetDraft.trim());
			meetOpen = false;
		} catch {
			// The store reports the error.
		} finally {
			meetSaving = false;
		}
	}

	function startIssueEdit(): void {
		issueDraft = store.board?.issue_url ?? '';
		issueOpen = !issueOpen;
	}

	async function saveIssue(event: SubmitEvent): Promise<void> {
		event.preventDefault();
		if (issueSaving) return;
		issueSaving = true;
		try {
			await store.setIssueURL(issueDraft.trim());
			issueOpen = false;
		} catch {
			// The store reports the error.
		} finally {
			issueSaving = false;
		}
	}

	async function deleteBoard(): Promise<void> {
		const board = store.board;
		if (!board) return;
		if (!confirm(`Delete the board “${board.name}” and all its cards? This cannot be undone.`))
			return;
		try {
			await boards.remove(board.id);
			await goto('/boards');
		} catch (err) {
			toasts.push(err instanceof Error ? err.message : 'Could not delete board', 'error');
		}
	}

	async function saveBoardName(): Promise<void> {
		const name = boardNameDraft.trim();
		if (!renaming) return;
		if (!name) {
			cancelBoardRename();
			return;
		}
		if (name === store.board?.name) {
			cancelBoardRename();
			return;
		}
		try {
			await store.renameBoard(name);
			cancelBoardRename();
		} catch {
			// The store reports the error.
		}
	}

	async function startAddColumn(): Promise<void> {
		addingColumn = true;
		await tick();
		columnInput?.focus();
	}

	async function addColumn(event: SubmitEvent): Promise<void> {
		event.preventDefault();
		const title = columnTitle.trim();
		if (!title) return;
		try {
			await store.createColumn(title);
			columnTitle = '';
			addingColumn = false;
		} catch {
			// The store reports the error.
		}
	}

	async function handleMove(
		cardId: string,
		columnId: string,
		position: { before_id?: string; after_id?: string }
	): Promise<void> {
		try {
			await store.moveCard(cardId, { column_id: columnId, ...position });
		} catch {
			// The store reports the error and reloads.
		}
	}

	function clearFilters(): void {
		store.filters = { ...noFilters };
	}

	async function importErrorMessage(response: Response): Promise<string> {
		try {
			const data = (await response.json()) as { detail?: string; title?: string; errors?: unknown };
			if (typeof data.detail === 'string' && data.detail) return data.detail;
			if (typeof data.title === 'string' && data.title) return data.title;
		} catch {
			// Fall through to the status code.
		}
		return `Import failed (${response.status})`;
	}

	async function exportBoard(format: 'json' | 'csv'): Promise<void> {
		if (dataBusy) return;
		dataBusy = true;
		dataStatus = `Exporting ${format.toUpperCase()}…`;
		try {
			const response = await fetch(
				`/api/v1/boards/${encodeURIComponent(store.boardId)}/export?format=${format}`,
				{ credentials: 'include' }
			);
			if (!response.ok) throw new Error(await importErrorMessage(response));
			const blob = await response.blob();
			const disposition = response.headers.get('content-disposition') ?? '';
			const match = disposition.match(/filename="?([^";]+)"?/i);
			const filename = match?.[1] || `lacard-board.${format}`;
			const url = URL.createObjectURL(blob);
			const anchor = document.createElement('a');
			anchor.href = url;
			anchor.download = filename;
			document.body.append(anchor);
			anchor.click();
			anchor.remove();
			setTimeout(() => URL.revokeObjectURL(url), 1000);
			toasts.push(`Board exported as ${format.toUpperCase()}.`, 'success');
		} catch (err) {
			toasts.push(err instanceof Error ? err.message : 'Could not export board', 'error');
		} finally {
			dataBusy = false;
			dataStatus = null;
		}
	}

	function startImport(format: 'json' | 'csv'): void {
		if (dataBusy || !importInput) return;
		importFormat = format;
		importInput.accept = format === 'csv' ? '.csv,text/csv' : '.json,application/json';
		importInput.value = '';
		importInput.click();
	}

	async function handleImportFile(event: Event): Promise<void> {
		const input = event.currentTarget as HTMLInputElement;
		const file = input.files?.[0];
		if (!file) return;
		if (file.size > 2_000_000) {
			toasts.push('Import file must be 2 MB or smaller.', 'error');
			return;
		}
		dataBusy = true;
		dataStatus = 'Importing board…';
		try {
			const data = await file.text();
			const response = await fetch(`/api/v1/boards/${encodeURIComponent(store.boardId)}/import`, {
				method: 'POST',
				credentials: 'include',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify({ format: importFormat, data })
			});
			if (!response.ok) throw new Error(await importErrorMessage(response));
			const result = (await response.json()) as { cards: number; columns: number };
			toasts.push(
				`Imported ${result.cards} ${result.cards === 1 ? 'card' : 'cards'} and ${result.columns} ${result.columns === 1 ? 'column' : 'columns'}.`,
				'success'
			);
			await store.load();
		} catch (err) {
			toasts.push(err instanceof Error ? err.message : 'Could not import board', 'error');
		} finally {
			dataBusy = false;
			dataStatus = null;
			input.value = '';
		}
	}

	function handleBoardMenuAction(value: string): void {
		switch (value) {
			case 'export-json':
				void exportBoard('json');
				break;
			case 'export-csv':
				void exportBoard('csv');
				break;
			case 'import-json':
				startImport('json');
				break;
			case 'import-csv':
				startImport('csv');
				break;
			case 'refresh':
				void store.load();
				break;
			case 'copy':
				copyOpen = true;
				break;
			case 'rename':
				void startBoardRename();
				break;
			case 'toggle-archived':
				store.showArchived = !store.showArchived;
				break;
			case 'toggle-subcards':
				store.setSubcardsCollapsed(!store.subcardsCollapsed);
				break;
			case 'delete':
				void deleteBoard();
				break;
		}
	}
</script>

<div class="board-view">
	<CursorLayer {store} />
	{#if copyOpen && store.board}
		<CopyBoardDialog board={store.board} onclose={() => (copyOpen = false)} />
	{/if}
	<input
		bind:this={importInput}
		type="file"
		class="board-file-input"
		aria-hidden="true"
		tabindex="-1"
		onchange={handleImportFile}
	/>
	<header class="board-head">
		<div class="title-block">
			<p class="eyebrow">Board</p>
			{#if renaming}
				<form
					class="rename-board"
					onsubmit={(event) => {
						event.preventDefault();
						void saveBoardName();
					}}
				>
					<input
						bind:this={boardNameInput}
						bind:value={boardNameDraft}
						maxlength="100"
						aria-label="Board name"
						onblur={() => void saveBoardName()}
						onkeydown={(event) => {
							if (event.key === 'Escape') cancelBoardRename();
						}}
					/>
				</form>
			{:else}
				<div class="title-row">
					<h1>{store.board?.name}</h1>
					<ObcBoardMenu
						boardName={store.board?.name ?? 'Board'}
						options={menuOptions}
						menuType="flyout"
						label="Board menu"
						onselect={handleBoardMenuAction}
					/>
					{#if store.board?.role === 'owner'}
						<button
							type="button"
							class="copy-board-trigger"
							title="Copy board"
							onclick={() => (copyOpen = true)}
						>
							<Icon name="copy" size={14} /> Copy board
						</button>
						<button
							type="button"
							class="rename-trigger"
							title="Rename board"
							aria-label="Rename board"
							onclick={() => void startBoardRename()}
						>
							<Icon name="edit" size={14} />
						</button>
						<button
							type="button"
							class="rename-trigger danger"
							title="Delete board"
							aria-label="Delete board"
							onclick={() => void deleteBoard()}
						>
							<Icon name="trash" size={14} />
						</button>
					{/if}
				</div>
			{/if}
			<p class="meta">
				{totalCards}
				{totalCards === 1 ? 'card' : 'cards'} · {store.members.length}
				{store.members.length === 1 ? 'member' : 'members'}
				{#if store.refreshing}<span class="sync">syncing…</span>{/if}
				{#if dataBusy}<span class="sync">{dataStatus ?? 'working…'}</span>{/if}
				{#if store.pointsCap !== null}
					<span class="points-summary" class:over={store.pointsOverCap}>
						· {formatEstimate(store.pointsUsage)}/{formatEstimate(store.pointsCap)} pt cap
					</span>
				{/if}
			</p>
		</div>
		<div class="people">
			<div class="members" aria-label="Board members">
				{#each store.members.slice(0, 6) as member (member.user_id)}
					<span class="member-avatar">
						<AvatarProfile
							name={member.display_name}
							email={member.email}
							imageUrl={member.avatar_url ?? ''}
							size={30}
							canRemove={canRemoveMember(member)}
							onRemove={() => requestRemoveMember(member)}
						/>
					</span>
				{/each}
				{#if store.members.length > 6}
					<span class="more-members">+{store.members.length - 6}</span>
				{/if}
			</div>
			<BoardMembersMenu
				members={store.members}
				canManage={store.board?.role === 'owner'}
				canRemove={canRemoveMember}
				removingId={removingMemberId}
				onRemove={requestRemoveMember}
			/>
			<PointsCapsPanel {store} />
			<TagManager {store} />
			<TemplateManager {store} />
			<div class="meet">
				{#if store.board?.meet_url}
					<a
						class="meet-link"
						href={store.board.meet_url}
						target="_blank"
						rel="noopener noreferrer external"
					>
						<Icon name="comment" size={15} /> Join call
					</a>
				{/if}
				{#if store.board?.role === 'owner'}
					<button
						type="button"
						class="meet-edit"
						aria-label={store.board?.meet_url ? 'Edit call link' : 'Set call link'}
						title={store.board?.meet_url ? 'Edit call link' : 'Set call link'}
						onclick={startMeetEdit}
					>
						<Icon name="edit" size={14} />
					</button>
				{/if}
				{#if meetOpen}
					<form class="meet-form" onsubmit={saveMeet}>
						<input
							type="url"
							bind:value={meetDraft}
							placeholder="https://meet.google.com/..."
							aria-label="Call link URL"
							maxlength="500"
						/>
						<button type="submit" disabled={meetSaving}>{meetSaving ? 'Saving…' : 'Save'}</button>
						<button type="button" onclick={() => (meetOpen = false)}>Cancel</button>
					</form>
				{/if}
			</div>
			<div class="issue">
				{#if store.board?.issue_url}
					<a
						class="issue-link"
						href={store.board.issue_url}
						target="_blank"
						rel="noopener noreferrer external"
					>
						<Icon name="alert" size={15} /> Issue link
					</a>
				{/if}
				{#if store.board?.role === 'owner'}
					<button
						type="button"
						class="issue-edit"
						aria-label={store.board?.issue_url ? 'Edit issue link' : 'Set issue link'}
						title={store.board?.issue_url ? 'Edit issue link' : 'Set issue link'}
						onclick={startIssueEdit}
					>
						<Icon name="alert" size={14} />
					</button>
				{/if}
				{#if issueOpen}
					<form class="issue-form" onsubmit={saveIssue}>
						<input
							type="url"
							bind:value={issueDraft}
							placeholder="https://example.com/issues/new"
							aria-label="Issue link URL"
							maxlength="500"
						/>
						<button type="submit" disabled={issueSaving}>{issueSaving ? 'Saving…' : 'Save'}</button>
						<button type="button" onclick={() => (issueOpen = false)}>Cancel</button>
					</form>
				{/if}
			</div>
			<BoardShare />
			{#if store.presence.length > 0}
				<div class="online" title="Online now">
					{#each store.presence.slice(0, 5) as user (user.id)}
						{@const member = store.members.find((item) => item.user_id === user.id)}
						<span class="online-person">
							<AvatarProfile
								name={user.name}
								email={member?.email ?? ''}
								imageUrl={member?.avatar_url ?? ''}
								size={26}
								align="right"
								canRemove={member ? canRemoveMember(member) : false}
								onRemove={() => (member ? requestRemoveMember(member) : undefined)}
							/>
							<span class="online-dot" aria-hidden="true"></span>
						</span>
					{/each}
					<span class="online-label">{store.presence.length} online</span>
				</div>
			{/if}
		</div>
	</header>

	{#if store.error}
		<div class="banner" role="status">
			<Icon name="alert" size={16} />
			<span>{store.error}</span>
			<button type="button" onclick={() => store.load()}>Retry</button>
		</div>
	{/if}

	<div class="view-tabs">
		<ObcTabRow
			tabs={viewTabs}
			selected={view}
			onSelect={(id) => (store.view = id as BoardViewMode)}
		/>
	</div>

	<div class="toolbar">
		<label class="search">
			<Icon name="search" size={16} />
			<input
				value={filters.query}
				placeholder="Search cards"
				aria-label="Search cards"
				oninput={(event) => (store.filters.query = event.currentTarget.value)}
			/>
		</label>

		<button
			type="button"
			class="chip"
			class:active={mine}
			onclick={() => (store.filters.assignee = mine ? '' : (session.user?.id ?? ''))}
		>
			<Icon name="user" size={15} /> My cards
		</button>

		<div class="chip-group" role="group" aria-label="Due date filter">
			{#each dueFilters as option (option.value)}
				<button
					type="button"
					class="chip"
					class:active={filters.due === option.value}
					onclick={() => (store.filters.due = option.value)}
				>
					{option.label}
				</button>
			{/each}
		</div>

		{#if store.tags.length > 0}
			<select
				value={filters.tag}
				aria-label="Filter by tag"
				class="tag-filter"
				onchange={(event) => (store.filters.tag = event.currentTarget.value)}
			>
				<option value="">All tags</option>
				{#each store.tags as boardTag (boardTag.id)}
					<option value={boardTag.id}>{boardTag.name}</option>
				{/each}
			</select>
		{/if}

		{#if filtering}
			<button type="button" class="clear" onclick={clearFilters}>Clear filters</button>
		{/if}

		<div class="toolbar-end">
			<button
				type="button"
				class="subcards-toggle"
				aria-pressed={store.showArchived}
				title="Show archived cards"
				onclick={() => (store.showArchived = !store.showArchived)}
			>
				<Icon name="lock" size={14} />
				Show archived{store.archivedCards.length > 0 ? ` (${store.archivedCards.length})` : ''}
			</button>
			<button
				type="button"
				class="subcards-toggle"
				aria-pressed={!store.subcardsCollapsed}
				title="Show sub-cards under their parent card"
				onclick={() => store.setSubcardsCollapsed(!store.subcardsCollapsed)}
			>
				<Icon name={store.subcardsCollapsed ? 'chevronRight' : 'chevron'} size={14} />
				Show subcards
			</button>
			<ChatPanel {store} />
		</div>
	</div>

	{#if filtering && view === 'board'}
		<p class="filter-hint">
			<Icon name="alert" size={14} /> Filters are active. Clear them to drag cards.
		</p>
	{/if}

	{#if view === 'board'}
		{#if store.columns.length === 0}
			<div class="empty-board">
				<h2>Start with a column</h2>
				<p>Columns hold cards. Add “Todo”, “Doing”, and “Done” to begin.</p>
				{#if addingColumn}
					<form class="column-form" onsubmit={addColumn}>
						<input
							bind:this={columnInput}
							bind:value={columnTitle}
							placeholder="Column title"
							maxlength="100"
							aria-label="New column title"
						/>
						<div class="add-actions">
							<button type="submit" class="primary">Add</button>
							<button
								type="button"
								onclick={() => {
									addingColumn = false;
									columnTitle = '';
								}}
							>
								Cancel
							</button>
						</div>
					</form>
				{:else}
					<button type="button" class="primary" onclick={startAddColumn}>
						<Icon name="plus" size={16} /> Add column
					</button>
				{/if}
			</div>
		{:else}
			<div class="board">
				{#each visibleColumns as column (column.id)}
					<BoardColumn {column} dragEnabled={!filtering} onMoveCard={handleMove} />
				{/each}

				<div class="add-column">
					{#if addingColumn}
						<form class="column-form" onsubmit={addColumn}>
							<input
								bind:this={columnInput}
								bind:value={columnTitle}
								placeholder="Column title"
								maxlength="100"
								aria-label="New column title"
							/>
							<div class="add-actions">
								<button type="submit" class="primary">Add</button>
								<button
									type="button"
									onclick={() => {
										addingColumn = false;
										columnTitle = '';
									}}
								>
									Cancel
								</button>
							</div>
						</form>
					{:else}
						<button type="button" class="add-column-trigger" onclick={startAddColumn}>
							<Icon name="plus" size={16} /> Add column
						</button>
					{/if}
				</div>
			</div>
		{/if}
	{:else if view === 'calendar'}
		<BoardCalendar columns={visibleColumns} />
	{:else if view === 'stats'}
		<BoardStats columns={visibleColumns} filtered={filtering} scope="board" />
	{/if}
</div>

<style>
	.board-file-input {
		display: none;
	}

	.board-view {
		position: relative;
		display: flex;
		flex-direction: column;
		gap: 14px;
		min-height: 100%;
		padding: 22px 22px 26px;
	}

	.board-head {
		display: flex;
		align-items: flex-end;
		justify-content: space-between;
		gap: 18px;
		flex-wrap: wrap;
	}

	.title-block {
		min-width: 0;
	}

	.title-row {
		display: flex;
		align-items: center;
		gap: 6px;
		min-width: 0;
	}

	.title-row h1 {
		margin: 0;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}

	.copy-board-trigger {
		display: inline-flex;
		align-items: center;
		gap: 5px;
		min-height: 28px;
		padding: 4px 9px;
		border: 1px solid var(--lacard-border);
		border-radius: 7px;
		background: transparent;
		color: inherit;
		font-size: 0.74rem;
		opacity: 0.8;
		flex: none;
	}

	.copy-board-trigger:hover,
	.copy-board-trigger:focus-visible {
		background: var(--lacard-hover);
		opacity: 1;
	}

	.rename-trigger {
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

	.title-row:hover .rename-trigger,
	.title-row:focus-within .rename-trigger {
		opacity: 0.6;
	}

	.rename-trigger:hover,
	.rename-trigger:focus-visible {
		opacity: 1;
		background: var(--lacard-hover);
	}

	.rename-board input {
		margin: 0;
		padding: 2px 6px;
		border: 1px solid var(--lacard-border-strong);
		border-radius: 6px;
		background: transparent;
		color: inherit;
		font-size: 1.5rem;
		font-weight: 700;
		letter-spacing: -0.03em;
		max-width: 100%;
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
		line-height: 1.05;
	}

	.meta {
		margin: 6px 0 0;
		font-size: 0.78rem;
		opacity: 0.55;
	}

	.points-summary.over {
		color: var(--alert-error-color);
		opacity: 1;
		font-weight: 600;
	}

	.sync {
		margin-left: 8px;
		font-style: italic;
	}

	.people {
		display: flex;
		align-items: center;
		gap: 16px;
		flex-wrap: wrap;
	}

	.meet,
	.issue {
		position: relative;
		display: flex;
		align-items: center;
		gap: 4px;
	}

	.meet-link,
	.meet-edit,
	.issue-link,
	.issue-edit {
		display: inline-flex;
		align-items: center;
		gap: 6px;
		min-height: 32px;
		padding: 5px 10px;
		border: 1px solid var(--lacard-border);
		border-radius: 8px;
		background: transparent;
		color: inherit;
		font-size: 0.76rem;
		text-decoration: none;
	}

	.meet-edit,
	.issue-edit {
		padding: 5px 7px;
	}

	.meet-link:hover,
	.meet-edit:hover,
	.issue-link:hover,
	.issue-edit:hover {
		background: var(--lacard-hover);
	}

	.meet-form,
	.issue-form {
		position: absolute;
		top: calc(100% + 8px);
		right: 0;
		z-index: 40;
		display: flex;
		gap: 5px;
		padding: 8px;
		border: 1px solid var(--lacard-border-strong);
		border-radius: 10px;
		background: var(--container-section-color);
		box-shadow: 0 16px 40px color-mix(in srgb, var(--lacard-shadow-color) 30%, transparent);
	}

	.meet-form input,
	.issue-form input {
		width: 220px;
		min-width: 0;
	}

	.meet-form button,
	.issue-form button {
		min-height: 32px;
		padding: 4px 8px;
		border: 1px solid var(--lacard-border);
		border-radius: 7px;
		background: transparent;
		color: inherit;
		font-size: 0.74rem;
	}

	.rename-trigger.danger {
		color: var(--alert-error-color);
	}

	.members {
		display: flex;
		align-items: center;
		gap: 0;
	}

	.member-avatar {
		position: relative;
		display: inline-flex;
	}

	.online {
		display: flex;
		align-items: center;
		gap: 0;
	}

	.online-person {
		position: relative;
		display: inline-flex;
		margin-left: -6px;
	}

	.online-person:first-child {
		margin-left: 0;
	}

	.online :global(.avatar) {
		border: 2px solid var(--container-backdrop-color);
	}

	.online-dot {
		position: absolute;
		right: 0;
		bottom: 0;
		width: 8px;
		height: 8px;
		border: 2px solid var(--container-backdrop-color);
		border-radius: 50%;
		background: var(--alert-success-color);
	}

	.online-label {
		margin-left: 8px;
		font-size: 0.7rem;
		opacity: 0.5;
		white-space: nowrap;
	}

	.members :global(.avatar) {
		margin-left: -5px;
		border: 2px solid var(--container-backdrop-color);
	}

	.more-members {
		display: inline-grid;
		place-items: center;
		width: 30px;
		height: 30px;
		margin-left: -5px;
		border-radius: 50%;
		background: var(--lacard-hover);
		border: 2px solid var(--container-backdrop-color);
		font-size: 0.68rem;
	}

	.banner {
		display: flex;
		align-items: center;
		gap: 9px;
		padding: 9px 12px;
		border: 1px solid color-mix(in srgb, var(--alert-error-color) 40%, transparent);
		border-radius: 9px;
		background: color-mix(in srgb, var(--alert-error-color) 8%, transparent);
		font-size: 0.8rem;
	}

	.banner span {
		flex: 1;
	}

	.banner button {
		border: 0;
		background: transparent;
		color: inherit;
		font-size: 0.78rem;
		text-decoration: underline;
	}

	.toolbar-end {
		margin-left: auto;
	}

	.view-tabs {
		min-width: 0;
		overflow-x: auto;
		padding-bottom: 2px;
	}

	.toolbar {
		display: flex;
		align-items: center;
		gap: 8px;
		flex-wrap: wrap;
	}

	.search {
		display: inline-flex;
		align-items: center;
		gap: 7px;
		min-width: 210px;
		padding: 7px 10px;
		border: 1px solid var(--lacard-border);
		border-radius: 8px;
		background: var(--lacard-surface);
		opacity: 0.85;
	}

	.search:focus-within {
		border-color: var(--border-focus-color);
		opacity: 1;
	}

	.search input {
		width: 100%;
		padding: 0;
		border: 0;
		background: transparent;
		font-size: 0.8rem;
	}

	.chip {
		display: inline-flex;
		align-items: center;
		gap: 5px;
		min-height: 32px;
		padding: 5px 10px;
		border: 1px solid var(--lacard-border);
		border-radius: 8px;
		background: transparent;
		color: inherit;
		font-size: 0.76rem;
	}

	.chip:hover {
		background: var(--lacard-hover);
	}

	.chip.active {
		border-color: var(--lacard-accent);
		background: var(--lacard-accent-soft);
		color: var(--lacard-accent-hover);
		box-shadow: 0 0 0 1px color-mix(in srgb, var(--lacard-accent) 22%, transparent);
		font-weight: 600;
	}

	.chip-group {
		display: inline-flex;
		gap: 4px;
	}

	.tag-filter {
		min-height: 32px;
		padding: 4px 9px;
		font-size: 0.76rem;
	}

	.toolbar-end {
		display: flex;
		align-items: center;
		gap: 6px;
		margin-left: auto;
	}

	.subcards-toggle {
		display: inline-flex;
		align-items: center;
		gap: 5px;
		min-height: 32px;
		padding: 4px 9px;
		border: 1px solid var(--lacard-border);
		border-radius: 8px;
		background: transparent;
		color: inherit;
		font-size: 0.76rem;
	}

	.subcards-toggle:hover {
		background: var(--lacard-hover);
	}

	.subcards-toggle[aria-pressed='true'] {
		border-color: var(--lacard-accent);
		background: var(--lacard-accent-soft);
		color: var(--lacard-accent-hover);
		box-shadow: 0 0 0 1px color-mix(in srgb, var(--lacard-accent) 28%, transparent);
		font-weight: 600;
	}

	.subcards-toggle[aria-pressed='true']:hover {
		background: color-mix(in srgb, var(--lacard-accent) 16%, var(--lacard-accent-soft));
	}

	.clear {
		border: 0;
		background: transparent;
		color: inherit;
		font-size: 0.76rem;
		text-decoration: underline;
		opacity: 0.65;
	}

	.filter-hint {
		display: flex;
		align-items: center;
		gap: 6px;
		margin: -4px 0 0;
		font-size: 0.75rem;
		opacity: 0.55;
	}

	.board {
		display: flex;
		align-items: flex-start;
		gap: 12px;
		overflow-x: auto;
		padding-bottom: 8px;
	}

	.add-column {
		width: 260px;
		flex: none;
	}

	.add-column form {
		display: flex;
		flex-direction: column;
		gap: 7px;
		padding: 10px;
		border: 1px solid var(--lacard-border);
		border-radius: 12px;
		background: color-mix(in srgb, var(--container-section-color) 52%, transparent);
	}

	.add-column input {
		width: 100%;
	}

	.add-actions {
		display: flex;
		gap: 6px;
	}

	.add-actions button {
		min-height: 30px;
		padding: 4px 9px;
		border: 1px solid var(--lacard-border);
		border-radius: 7px;
		background: transparent;
		color: inherit;
		font-size: 0.75rem;
	}

	.add-actions .primary {
		background: var(--element-active-color);
		border-color: transparent;
		color: var(--container-backdrop-color);
	}

	.add-column-trigger {
		display: flex;
		align-items: center;
		gap: 7px;
		width: 100%;
		min-height: 46px;
		padding: 10px;
		border: 1px dashed var(--lacard-border-strong);
		border-radius: 12px;
		background: transparent;
		color: inherit;
		font-size: 0.8rem;
		opacity: 0.55;
	}

	.add-column-trigger:hover {
		background: var(--lacard-hover);
		opacity: 1;
	}

	.empty-board {
		max-width: 460px;
		margin: 8vh auto;
		padding: 28px;
		border: 1px solid var(--lacard-border);
		border-radius: 14px;
		background: var(--lacard-surface);
		text-align: center;
	}

	.empty-board h2 {
		margin: 0 0 8px;
		font-size: 1.2rem;
		letter-spacing: -0.02em;
	}

	.empty-board p {
		margin: 0 0 18px;
		font-size: 0.84rem;
		line-height: 1.55;
		opacity: 0.6;
	}

	.column-form {
		display: flex;
		flex-direction: column;
		gap: 7px;
		width: 100%;
		max-width: 320px;
		margin: 4px auto 0;
		text-align: left;
	}

	.primary {
		display: inline-flex;
		align-items: center;
		justify-content: center;
		gap: 7px;
		min-height: 38px;
		padding: 7px 14px;
		border: 0;
		border-radius: 8px;
		background: var(--element-active-color);
		color: var(--container-backdrop-color);
		font-size: 0.8rem;
		font-weight: 600;
	}

	@media (max-width: 820px) {
		.board-view {
			padding: 16px 14px 20px;
		}

		.members {
			display: none;
		}
	}
</style>
