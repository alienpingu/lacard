<script lang="ts">
	import { goto } from '$app/navigation';
	import { getContext } from 'svelte';

	import { api, errorMessage, unwrap } from '$lib/api/client';
	import type { Card, ChecklistItem, Tag, UpdateCardBody } from '$lib/api/types';
	import type { BoardStore } from '$lib/stores/board.svelte';
	import { fromDateTimeLocal, toDateTimeLocal } from '$lib/utils/date';
	import { blockingCandidates } from '$lib/utils/tree';

	import DueBadge from './DueBadge.svelte';
	import Icon from './Icon.svelte';
	import Spinner from './Spinner.svelte';
	import TagChip from './TagChip.svelte';

	let { cardId }: { cardId: string } = $props();

	const store = getContext<BoardStore>('board');

	let card = $state<Card | null>(null);
	let loading = $state(true);
	let error = $state<string | null>(null);
	let title = $state('');
	let description = $state('');
	let startValue = $state('');
	let dueValue = $state('');
	let estimateValue = $state<number | undefined>(undefined);
	let blockedByValue = $state('');
	let fieldError = $state<string | null>(null);
	let newChecklist = $state('');
	let newSubCard = $state('');
	let newTagName = $state('');
	let newTagColor = $state('#36b37e');
	let titleInput: HTMLInputElement | undefined = $state();
	let request = 0;
	let focused = false;

	const checklist = $derived(card?.checklist ?? []);
	const children = $derived(card?.children ?? []);
	const checklistDone = $derived(checklist.filter((item) => item.done).length);
	const isSubCard = $derived(Boolean(card?.parent_id));
	const blocker = $derived(
		card?.blocked_by_card_id ? store.findCard(card.blocked_by_card_id) : null
	);
	const blockerOptions = $derived(card ? blockingCandidates(store.columns, card.id) : []);

	$effect(() => {
		if (!cardId) return;
		focused = false;
		void load();
	});

	$effect(() => {
		if (card?.id === cardId && !focused && titleInput) {
			focused = true;
			titleInput.focus();
		}
	});

	async function load(background = false): Promise<void> {
		const id = ++request;
		if (!background) loading = true;
		error = null;
		try {
			const data = await unwrap<Card>(
				await api.GET('/v1/cards/{cardID}', { params: { path: { cardID: cardId } } })
			);
			if (id !== request) return;
			card = data;
			if (!background) {
				title = data.title;
				description = data.description;
				startValue = toDateTimeLocal(data.start_at);
				dueValue = toDateTimeLocal(data.due_at);
				estimateValue = data.estimate ?? undefined;
				blockedByValue = data.blocked_by_card_id ?? '';
				fieldError = null;
			}
		} catch (err) {
			if (id !== request) return;
			error = errorMessage(err);
		} finally {
			if (id === request) loading = false;
		}
	}

	async function save(patch: UpdateCardBody): Promise<boolean> {
		if (!card) return false;
		try {
			await store.updateCard(card.id, patch);
			await load(true);
			return true;
		} catch {
			// The store reports the error.
			return false;
		}
	}

	function restoreFields(): void {
		if (!card) return;
		startValue = toDateTimeLocal(card.start_at);
		dueValue = toDateTimeLocal(card.due_at);
		estimateValue = card.estimate ?? undefined;
		blockedByValue = card.blocked_by_card_id ?? '';
	}

	function scheduleError(startIso?: string | null, dueIso?: string | null): string | null {
		if (!startIso || !dueIso) return null;
		return new Date(startIso).getTime() > new Date(dueIso).getTime()
			? 'Start date must be on or before the end date.'
			: null;
	}

	async function commitTitle(): Promise<void> {
		if (!card) return;
		const value = title.trim();
		if (!value || value === card.title) {
			title = card.title;
			return;
		}
		await save({ title: value });
	}

	async function commitDescription(): Promise<void> {
		if (!card || description === card.description) return;
		await save({ description });
	}

	async function commitStart(): Promise<void> {
		if (!card) return;
		const iso = fromDateTimeLocal(startValue);
		if (!iso) {
			if (card.start_at) await clearStart();
			return;
		}
		const conflict = scheduleError(iso, card.due_at);
		if (conflict) {
			fieldError = conflict;
			return;
		}
		if (card.start_at && new Date(card.start_at).getTime() === new Date(iso).getTime()) return;
		fieldError = null;
		if (!(await save({ start_at: iso }))) restoreFields();
	}

	async function clearStart(): Promise<void> {
		startValue = '';
		fieldError = null;
		if (!(await save({ clear_start_at: true }))) restoreFields();
	}

	async function commitDue(): Promise<void> {
		if (!card) return;
		const iso = fromDateTimeLocal(dueValue);
		if (!iso) {
			if (card.due_at) await clearDue();
			return;
		}
		const conflict = scheduleError(card.start_at, iso);
		if (conflict) {
			fieldError = conflict;
			return;
		}
		if (card.due_at && new Date(card.due_at).getTime() === new Date(iso).getTime()) return;
		fieldError = null;
		if (!(await save({ due_at: iso }))) restoreFields();
	}

	async function clearDue(): Promise<void> {
		dueValue = '';
		fieldError = null;
		if (!(await save({ clear_due_at: true }))) restoreFields();
	}

	async function commitEstimate(): Promise<void> {
		if (!card) return;
		if (estimateValue == null) {
			if (card.estimate != null) await clearEstimate();
			return;
		}
		if (!Number.isFinite(estimateValue) || estimateValue < 0) {
			fieldError = 'Estimate must be zero or greater.';
			return;
		}
		if (card.estimate != null && card.estimate === estimateValue) return;
		fieldError = null;
		if (!(await save({ estimate: estimateValue }))) restoreFields();
	}

	async function clearEstimate(): Promise<void> {
		estimateValue = undefined;
		fieldError = null;
		if (!(await save({ clear_estimate: true }))) restoreFields();
	}

	async function changeBlocker(event: Event): Promise<void> {
		const value = (event.currentTarget as HTMLSelectElement).value;
		blockedByValue = value;
		fieldError = null;
		const ok = await save(value ? { blocked_by_card_id: value } : { clear_blocked_by: true });
		if (!ok) restoreFields();
	}

	async function clearBlocker(): Promise<void> {
		blockedByValue = '';
		fieldError = null;
		if (!(await save({ clear_blocked_by: true }))) restoreFields();
	}

	async function changeAssignee(event: Event): Promise<void> {
		const value = (event.currentTarget as HTMLSelectElement).value;
		await save(value ? { assignee_id: value } : { clear_assignee: true });
	}

	async function toggleDone(): Promise<void> {
		if (!card) return;
		await save({ done: !card.done });
	}

	async function moveToColumn(event: Event): Promise<void> {
		if (!card) return;
		const columnId = (event.currentTarget as HTMLSelectElement).value;
		if (!columnId) return;
		try {
			await store.moveCard(card.id, { column_id: columnId });
			await load(true);
		} catch {
			// The store reports the error.
		}
	}

	function hasTag(tagId: string): boolean {
		return (card?.tags ?? []).some((tag) => tag.id === tagId);
	}

	async function toggleTag(tag: Tag): Promise<void> {
		if (!card) return;
		const current = (card.tags ?? []).map((item) => item.id);
		const ids = current.includes(tag.id)
			? current.filter((id) => id !== tag.id)
			: [...current, tag.id];
		try {
			await store.setCardTags(card.id, ids);
			await load(true);
		} catch {
			// The store reports the error.
		}
	}

	async function addTag(event: SubmitEvent): Promise<void> {
		event.preventDefault();
		const name = newTagName.trim();
		if (!name) return;
		try {
			await store.createTag(name, newTagColor);
			newTagName = '';
			await load(true);
		} catch {
			// The store reports the error.
		}
	}

	async function toggleChecklist(item: ChecklistItem): Promise<void> {
		try {
			await store.updateChecklistItem(item.id, { done: !item.done });
			await load(true);
		} catch {
			// The store reports the error.
		}
	}

	async function addChecklist(event: SubmitEvent): Promise<void> {
		event.preventDefault();
		const text = newChecklist.trim();
		if (!card || !text) return;
		try {
			await store.addChecklistItem(card.id, text);
			newChecklist = '';
			await load(true);
		} catch {
			// The store reports the error.
		}
	}

	async function removeChecklist(item: ChecklistItem): Promise<void> {
		try {
			await store.deleteChecklistItem(item.id);
			await load(true);
		} catch {
			// The store reports the error.
		}
	}

	async function addSubCard(event: SubmitEvent): Promise<void> {
		event.preventDefault();
		const value = newSubCard.trim();
		if (!card || !value) return;
		try {
			await store.createSubCard(card.id, value);
			newSubCard = '';
			await load(true);
		} catch {
			// The store reports the error.
		}
	}

	async function toggleChild(child: Card): Promise<void> {
		try {
			await store.updateCard(child.id, { done: !child.done });
			await load(true);
		} catch {
			// The store reports the error.
		}
	}

	async function removeCard(): Promise<void> {
		if (!card) return;
		if (!confirm(`Delete “${card.title}” and its sub-cards?`)) return;
		try {
			await store.deleteCard(card.id);
			await goto(`/b/${store.boardId}`, { replaceState: true });
		} catch {
			// The store reports the error.
		}
	}

	function close(): void {
		// Replace the card entry so Back returns to the previous page instead
		// of immediately reopening the drawer.
		void goto(`/b/${store.boardId}`, { replaceState: true });
	}

	function handleKeydown(event: KeyboardEvent): void {
		if (event.key === 'Escape') close();
	}
</script>

<svelte:head>
	<title>{card ? `${card.title} · LaCard` : 'Card · LaCard'}</title>
</svelte:head>

<svelte:window onkeydown={handleKeydown} />

<button type="button" class="backdrop" aria-label="Close card" onclick={close}></button>

<div class="drawer" role="dialog" aria-modal="true" aria-labelledby="card-title">
	{#if loading && !card}
		<div class="state"><Spinner /><span>Loading card…</span></div>
	{:else if error && !card}
		<div class="state error">
			<Icon name="alert" size={20} />
			<p>{error}</p>
			<button type="button" onclick={() => load()}>Retry</button>
			<button type="button" onclick={close}>Close</button>
		</div>
	{:else if card}
		<header class="drawer-head">
			<span class="eyebrow">Card</span>
			<input
				id="card-title"
				class="title-input"
				bind:this={titleInput}
				bind:value={title}
				maxlength="200"
				aria-label="Card title"
				onblur={commitTitle}
				onkeydown={(event) => {
					if (event.key === 'Enter') {
						event.preventDefault();
						event.currentTarget.blur();
					}
				}}
			/>
			<button type="button" class="icon-button" aria-label="Close card" onclick={close}>
				<Icon name="close" size={18} />
			</button>
		</header>

		<div class="drawer-body">
			<div class="quick-row">
				<button type="button" class="done-toggle" class:done={card.done} onclick={toggleDone}>
					<span class="done-box">
						{#if card.done}<Icon name="check" size={12} />{/if}
					</span>
					{card.done ? 'Completed' : 'Mark complete'}
				</button>
				<DueBadge {card} />
			</div>

			<section class="section">
				<label class="label" for="card-description">Description</label>
				<textarea
					id="card-description"
					bind:value={description}
					rows="4"
					maxlength="20000"
					placeholder="Add more detail…"
					onblur={commitDescription}></textarea>
			</section>

			<section class="section grid">
				<div>
					<label class="label" for="card-start">Start date</label>
					<div class="inline">
						<input
							id="card-start"
							type="datetime-local"
							bind:value={startValue}
							onchange={commitStart}
						/>
						{#if startValue}
							<button
								type="button"
								class="icon-button"
								aria-label="Clear start date"
								onclick={clearStart}
							>
								<Icon name="close" size={14} />
							</button>
						{/if}
					</div>
				</div>

				<div>
					<label class="label" for="card-due">End date</label>
					<div class="inline">
						<input id="card-due" type="datetime-local" bind:value={dueValue} onchange={commitDue} />
						{#if dueValue}
							<button
								type="button"
								class="icon-button"
								aria-label="Clear end date"
								onclick={clearDue}
							>
								<Icon name="close" size={14} />
							</button>
						{/if}
					</div>
				</div>

				<div>
					<label class="label" for="card-estimate">Estimate (points)</label>
					<div class="inline">
						<input
							id="card-estimate"
							type="number"
							min="0"
							step="0.5"
							placeholder="—"
							bind:value={estimateValue}
							onchange={commitEstimate}
							onblur={commitEstimate}
						/>
						{#if estimateValue != null}
							<button
								type="button"
								class="icon-button"
								aria-label="Clear estimate"
								onclick={clearEstimate}
							>
								<Icon name="close" size={14} />
							</button>
						{/if}
					</div>
				</div>

				<div>
					<label class="label" for="card-assignee">Assignee</label>
					<select id="card-assignee" value={card.assignee_id ?? ''} onchange={changeAssignee}>
						<option value="">Unassigned</option>
						{#each store.members as member (member.user_id)}
							<option value={member.user_id}>{member.display_name}</option>
						{/each}
					</select>
				</div>

				{#if !isSubCard}
					<div>
						<label class="label" for="card-column">Column</label>
						<select id="card-column" value={card.column_id ?? ''} onchange={moveToColumn}>
							{#each store.columns as column (column.id)}
								<option value={column.id}>{column.title}</option>
							{/each}
						</select>
					</div>
				{:else}
					<div class="subcard-note">
						<span class="label">Placement</span>
						<p>Sub-card follows its parent card's column.</p>
					</div>
				{/if}
			</section>

			<section class="section">
				<label class="label" for="card-blocked-by">Blocked by</label>
				<div class="inline">
					<select id="card-blocked-by" bind:value={blockedByValue} onchange={changeBlocker}>
						<option value="">Not blocked</option>
						{#each blockerOptions as option (option.card.id)}
							<option value={option.card.id}>
								{'— '.repeat(option.depth)}{option.card.title} · {option.columnTitle}
							</option>
						{/each}
					</select>
					{#if blockedByValue}
						<button
							type="button"
							class="icon-button"
							aria-label="Clear blocking card"
							onclick={clearBlocker}
						>
							<Icon name="close" size={14} />
						</button>
					{/if}
				</div>
				{#if card.blocked_by_card_id}
					<p class="blocked-note">
						<Icon name="lock" size={13} />
						{#if card.blocked}
							Blocked by
						{:else}
							Not blocking; the linked card is complete:
						{/if}
						<a href={`/b/${store.boardId}/c/${card.blocked_by_card_id}`}>
							{blocker?.title ?? card.blocked_by_card_id}
						</a>
					</p>
				{/if}
				{#if fieldError}
					<p class="field-error" role="alert">{fieldError}</p>
				{/if}
			</section>

			<section class="section">
				<span class="label">Tags</span>
				<div class="tags">
					{#each store.tags as tag (tag.id)}
						<TagChip {tag} active={hasTag(tag.id)} onclick={() => toggleTag(tag)} />
					{/each}
					{#if store.tags.length === 0}
						<p class="muted">No tags yet. Add one below.</p>
					{/if}
				</div>
				<form class="tag-form" onsubmit={addTag}>
					<input type="color" bind:value={newTagColor} aria-label="Tag color" />
					<input bind:value={newTagName} placeholder="New tag name" maxlength="40" />
					<button type="submit" class="small">Add tag</button>
				</form>
			</section>

			<section class="section">
				<div class="section-head">
					<span class="label">Checklist</span>
					{#if checklist.length > 0}
						<span class="progress-text">{checklistDone}/{checklist.length}</span>
					{/if}
				</div>
				{#if checklist.length > 0}
					<div class="progress" aria-hidden="true">
						<span style={`width:${(checklistDone / checklist.length) * 100}%`}></span>
					</div>
				{/if}
				<ul class="checklist">
					{#each checklist as item (item.id)}
						<li class:done={item.done}>
							<input
								type="checkbox"
								checked={item.done}
								onchange={() => toggleChecklist(item)}
								aria-label={`Toggle ${item.text}`}
							/>
							<span>{item.text}</span>
							<button
								type="button"
								class="icon-button tiny"
								aria-label={`Delete ${item.text}`}
								onclick={() => removeChecklist(item)}
							>
								<Icon name="trash" size={13} />
							</button>
						</li>
					{/each}
				</ul>
				<form class="add-row" onsubmit={addChecklist}>
					<input bind:value={newChecklist} placeholder="Add checklist item" maxlength="500" />
					<button type="submit" class="small">Add</button>
				</form>
			</section>

			<section class="section">
				<div class="section-head">
					<span class="label">Sub-cards</span>
					<span class="progress-text">{children.length}</span>
				</div>
				<ul class="children">
					{#each children as child (child.id)}
						<li class:done={child.done}>
							<input
								type="checkbox"
								checked={child.done}
								onchange={() => toggleChild(child)}
								aria-label={`Toggle ${child.title}`}
							/>
							<a href={`/b/${store.boardId}/c/${child.id}`}>{child.title}</a>
							<DueBadge card={child} />
						</li>
					{/each}
				</ul>
				<form class="add-row" onsubmit={addSubCard}>
					<input bind:value={newSubCard} placeholder="Add sub-card" maxlength="200" />
					<button type="submit" class="small">Add</button>
				</form>
			</section>

			<section class="section danger-zone">
				<span class="label">Danger zone</span>
				<button type="button" class="danger-button" onclick={removeCard}>
					<Icon name="trash" size={15} /> Delete card
				</button>
			</section>
		</div>
	{/if}
</div>

<style>
	.backdrop {
		position: fixed;
		z-index: 60;
		inset: 0;
		border: 0;
		background: rgb(0 0 0 / 42%);
		backdrop-filter: blur(1px);
	}

	.drawer {
		position: fixed;
		z-index: 61;
		top: 0;
		right: 0;
		bottom: 0;
		display: flex;
		flex-direction: column;
		width: min(580px, 100vw);
		border-left: 1px solid var(--lacard-border-strong);
		background: var(--container-backdrop-color);
		box-shadow: -24px 0 64px rgb(0 0 0 / 35%);
	}

	.drawer-head {
		display: flex;
		align-items: flex-start;
		gap: 10px;
		padding: 20px 18px 14px;
		border-bottom: 1px solid var(--lacard-border);
	}

	.eyebrow {
		position: absolute;
		margin-top: -2px;
		font-size: 0.62rem;
		font-weight: 600;
		letter-spacing: 0.16em;
		text-transform: uppercase;
		opacity: 0.4;
	}

	.title-input {
		width: 100%;
		margin-top: 14px;
		padding: 4px 6px;
		border: 1px solid transparent;
		border-radius: 7px;
		background: transparent;
		font-size: 1.35rem;
		font-weight: 600;
		letter-spacing: -0.025em;
		line-height: 1.2;
	}

	.title-input:hover {
		background: var(--lacard-hover);
	}

	.title-input:focus {
		border-color: var(--border-focus-color);
		background: var(--lacard-surface);
	}

	.icon-button {
		display: inline-grid;
		place-items: center;
		width: 32px;
		height: 32px;
		border: 1px solid transparent;
		border-radius: 7px;
		background: transparent;
		color: inherit;
		flex: none;
	}

	.icon-button:hover {
		background: var(--lacard-hover);
		border-color: var(--lacard-border);
	}

	.icon-button.tiny {
		width: 24px;
		height: 24px;
		margin-left: auto;
		opacity: 0.5;
	}

	.icon-button.tiny:hover {
		opacity: 1;
	}

	.drawer-body {
		display: flex;
		flex-direction: column;
		gap: 0;
		overflow-y: auto;
		padding: 0 18px 28px;
	}

	.quick-row {
		display: flex;
		align-items: center;
		gap: 14px;
		padding: 14px 0;
		border-bottom: 1px solid var(--lacard-border);
	}

	.done-toggle {
		display: inline-flex;
		align-items: center;
		gap: 7px;
		padding: 4px 7px 4px 4px;
		border: 1px solid transparent;
		border-radius: 7px;
		background: transparent;
		color: inherit;
		font-size: 0.78rem;
	}

	.done-toggle:hover {
		background: var(--lacard-hover);
	}

	.done-box {
		display: inline-grid;
		place-items: center;
		width: 18px;
		height: 18px;
		border: 1px solid var(--lacard-border-strong);
		border-radius: 5px;
	}

	.done-toggle.done .done-box {
		background: var(--alert-success-color, #36b37e);
		border-color: transparent;
		color: #fff;
	}

	.section {
		padding: 16px 0;
		border-bottom: 1px solid var(--lacard-border);
	}

	.section:last-child {
		border-bottom: 0;
	}

	.section.grid {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(160px, 1fr));
		gap: 14px;
	}

	.label {
		display: block;
		margin-bottom: 7px;
		font-size: 0.66rem;
		font-weight: 600;
		letter-spacing: 0.13em;
		text-transform: uppercase;
		opacity: 0.45;
	}

	.section textarea,
	.section input:not([type='checkbox']):not([type='color']),
	.section select {
		width: 100%;
	}

	.section textarea {
		resize: vertical;
		min-height: 92px;
		line-height: 1.5;
	}

	.inline {
		display: flex;
		gap: 4px;
		align-items: center;
	}

	.inline select {
		flex: 1;
		min-width: 0;
	}

	.blocked-note {
		display: flex;
		align-items: center;
		flex-wrap: wrap;
		gap: 6px;
		margin: 10px 0 0;
		font-size: 0.78rem;
		opacity: 0.75;
	}

	.blocked-note a {
		color: inherit;
	}

	.field-error {
		margin: 10px 0 0;
		font-size: 0.78rem;
		color: var(--alert-error-color, #ff5630);
	}

	.subcard-note p {
		margin: 0;
		font-size: 0.78rem;
		opacity: 0.55;
	}

	.tags {
		display: flex;
		flex-wrap: wrap;
		gap: 6px;
		margin-bottom: 10px;
	}

	.muted {
		margin: 0;
		font-size: 0.78rem;
		opacity: 0.5;
	}

	.tag-form {
		display: flex;
		align-items: center;
		gap: 6px;
	}

	.tag-form input[type='color'] {
		width: 34px;
		height: 34px;
		padding: 2px;
		border: 1px solid var(--lacard-border);
		border-radius: 7px;
		background: transparent;
	}

	.tag-form input:not([type='color']) {
		flex: 1;
	}

	.small {
		min-height: 34px;
		padding: 5px 11px;
		border: 1px solid var(--lacard-border);
		border-radius: 7px;
		background: transparent;
		color: inherit;
		font-size: 0.76rem;
		white-space: nowrap;
	}

	.small:hover {
		background: var(--lacard-hover);
	}

	.section-head {
		display: flex;
		align-items: baseline;
		justify-content: space-between;
		gap: 10px;
	}

	.progress-text {
		font-size: 0.72rem;
		opacity: 0.5;
	}

	.progress {
		height: 4px;
		margin: -1px 0 10px;
		border-radius: 999px;
		background: var(--lacard-hover);
		overflow: hidden;
	}

	.progress span {
		display: block;
		height: 100%;
		border-radius: inherit;
		background: var(--alert-success-color, #36b37e);
		transition: width 140ms ease;
	}

	.checklist,
	.children {
		display: flex;
		flex-direction: column;
		gap: 2px;
		margin: 0 0 9px;
		padding: 0;
		list-style: none;
	}

	.checklist li,
	.children li {
		display: flex;
		align-items: center;
		gap: 8px;
		min-height: 32px;
		padding: 3px 4px;
		border-radius: 6px;
		font-size: 0.82rem;
	}

	.checklist li:hover,
	.children li:hover {
		background: var(--lacard-hover);
	}

	.checklist li.done > span,
	.children li.done a {
		text-decoration: line-through;
		opacity: 0.5;
	}

	.checklist input,
	.children input {
		width: 16px;
		height: 16px;
		accent-color: var(--alert-success-color, #36b37e);
	}

	.children a {
		flex: 1;
		min-width: 0;
		color: inherit;
		text-decoration: none;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}

	.children a:hover {
		text-decoration: underline;
	}

	.add-row {
		display: flex;
		gap: 6px;
	}

	.add-row input {
		flex: 1;
	}

	.danger-zone {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 12px;
	}

	.danger-zone .label {
		margin: 0;
	}

	.danger-button {
		display: inline-flex;
		align-items: center;
		gap: 6px;
		padding: 7px 10px;
		border: 1px solid color-mix(in srgb, var(--alert-error-color, #ff5630) 45%, transparent);
		border-radius: 7px;
		background: transparent;
		color: var(--alert-error-color, #ff5630);
		font-size: 0.76rem;
	}

	.danger-button:hover {
		background: color-mix(in srgb, var(--alert-error-color, #ff5630) 10%, transparent);
	}

	.state {
		display: flex;
		flex: 1;
		flex-direction: column;
		align-items: center;
		justify-content: center;
		gap: 12px;
		padding: 40px;
		text-align: center;
		font-size: 0.85rem;
		opacity: 0.75;
	}

	.state.error p {
		max-width: 34ch;
		margin: 0;
	}

	.state button {
		padding: 6px 12px;
		border: 1px solid var(--lacard-border);
		border-radius: 7px;
		background: transparent;
		color: inherit;
	}

	@media (max-width: 620px) {
		.drawer-head {
			padding: 16px 14px 12px;
		}

		.drawer-body {
			padding: 0 14px 24px;
		}
	}
</style>
