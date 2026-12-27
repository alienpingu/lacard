<script lang="ts">
	import { goto } from '$app/navigation';
	import { getContext } from 'svelte';
	import { dndzone, SOURCES, TRIGGERS, type DndEvent } from 'svelte-dnd-action';

	import { api, errorMessage, unwrap } from '$lib/api/client';
	import type { Card, ChecklistItem, Tag, UpdateCardBody } from '$lib/api/types';
	import type { BoardStore } from '$lib/stores/board.svelte';
	import { boards } from '$lib/stores/boards.svelte';
	import { toasts } from '$lib/stores/toast.svelte';
	import { formatEstimate, fromDateTimeLocal, toDateTimeLocal } from '$lib/utils/date';
	import { moveTargetFor, sameCardOrder } from '$lib/utils/dnd';
	import { tokenizeText } from '$lib/utils/links';
	import { DEFAULT_TAG_COLOR } from '$lib/utils/palette';
	import { blockingCandidates } from '$lib/utils/tree';

	import CardComments from './CardComments.svelte';
	import DueBadge from './DueBadge.svelte';
	import Icon from './Icon.svelte';
	import MentionText from './MentionText.svelte';
	import MentionTextarea from './MentionTextarea.svelte';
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
	let templateName = $state('');
	let savingTemplate = $state(false);
	let templateMessage = $state<string | null>(null);
	let newChecklist = $state('');
	let newSubCard = $state('');
	let newTagName = $state('');
	let newTagColor = $state(DEFAULT_TAG_COLOR);
	let newFieldLabel = $state('');
	let newFieldType = $state<'text' | 'number' | 'formula'>('text');
	let newFieldExpression = $state('');
	let titleInput: HTMLInputElement | undefined = $state();
	let modalElement: HTMLDivElement | undefined = $state();
	let request = 0;
	let focused = false;
	let lastVersion = 0;
	let refreshTimer: ReturnType<typeof setTimeout> | null = null;
	let duplicating = $state(false);
	let copyOpen = $state(false);
	let copying = $state(false);
	let copyBoardId = $state('');
	let copyColumnId = $state('');
	let copyColumns = $state<{ id: string; title: string }[]>([]);
	const copyTargets = $derived(boards.items.filter((board) => board.id !== store.boardId));
	let childItems = $state<Card[]>([]);

	const checklist = $derived(card?.checklist ?? []);
	const children = $derived(card?.children ?? []);
	const checklistDone = $derived(checklist.filter((item) => item.done).length);
	const descriptionLinks = $derived(
		tokenizeText(description).flatMap((token) =>
			token.kind === 'link' ? [{ text: token.text, href: token.href }] : []
		)
	);
	const isSubCard = $derived(Boolean(card?.parent_id));
	const columnTitle = $derived(
		store.columns.find((column) => column.id === card?.column_id)?.title ?? '—'
	);
	const blocker = $derived(
		card?.blocked_by_card_id ? store.findCard(card.blocked_by_card_id) : null
	);
	const blockerOptions = $derived(card ? blockingCandidates(store.columns, card.id) : []);
	const assignedIds = $derived(
		card
			? card.assignee_ids?.length
				? card.assignee_ids
				: card.assignee_id
					? [card.assignee_id]
					: []
			: []
	);
	const unassignedMembers = $derived(
		store.members.filter((member) => !assignedIds.includes(member.user_id))
	);

	$effect.pre(() => {
		if (!store.dragging && !store.moving) childItems = children;
	});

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

	$effect(() => {
		if (!modalElement) return;
		const previouslyFocused = document.activeElement as HTMLElement | null;
		const previousOverflow = document.body.style.overflow;
		document.body.style.overflow = 'hidden';

		function focusable(): HTMLElement[] {
			if (!modalElement) return [];
			return Array.from(
				modalElement.querySelectorAll<HTMLElement>(
					'a[href], button:not([disabled]), input:not([disabled]), select:not([disabled]), textarea:not([disabled]), [tabindex]:not([tabindex="-1"])'
				)
			).filter((element) => element.offsetParent !== null);
		}

		function handleTab(event: KeyboardEvent): void {
			if (event.key !== 'Tab') return;
			const items = focusable();
			if (items.length === 0) return;
			const first = items[0];
			const last = items[items.length - 1];
			if (event.shiftKey && document.activeElement === first) {
				event.preventDefault();
				last.focus();
			} else if (!event.shiftKey && document.activeElement === last) {
				event.preventDefault();
				first.focus();
			}
		}

		document.addEventListener('keydown', handleTab);
		return () => {
			document.removeEventListener('keydown', handleTab);
			document.body.style.overflow = previousOverflow;
			previouslyFocused?.focus();
		};
	});

	$effect(() => {
		const version = store.snapshot?.board.version;
		if (version === undefined || !cardId) return;
		if (lastVersion === 0) {
			lastVersion = version;
			return;
		}
		if (version !== lastVersion) {
			lastVersion = version;
			if (refreshTimer !== null) clearTimeout(refreshTimer);
			refreshTimer = setTimeout(() => {
				refreshTimer = null;
				void load(true);
			}, 120);
		}
		return () => {
			if (refreshTimer !== null) {
				clearTimeout(refreshTimer);
				refreshTimer = null;
			}
		};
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

	async function addAssignee(event: Event): Promise<void> {
		if (!card) return;
		const value = (event.currentTarget as HTMLSelectElement).value;
		if (!value) return;
		(event.currentTarget as HTMLSelectElement).value = '';
		if (assignedIds.includes(value)) return;
		try {
			await store.setCardAssignees(card.id, [...assignedIds, value]);
			await load(true);
		} catch {
			// The store reports the error.
		}
	}

	async function removeAssignee(userId: string): Promise<void> {
		if (!card) return;
		try {
			await store.setCardAssignees(
				card.id,
				assignedIds.filter((id) => id !== userId)
			);
			await load(true);
		} catch {
			// The store reports the error.
		}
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

	async function setCustomFieldValue(fieldId: string, value: string): Promise<void> {
		if (!card) return;
		try {
			await store.setCardCustomFieldValue(card.id, fieldId, value);
			await load(true);
		} catch {
			// The store reports the error.
		}
	}

	async function addCustomField(event: SubmitEvent): Promise<void> {
		event.preventDefault();
		const label = newFieldLabel.trim();
		if (!label) return;
		try {
			await store.createCustomField(
				label,
				newFieldType,
				false,
				newFieldType === 'formula' ? newFieldExpression : ''
			);
			newFieldLabel = '';
			newFieldExpression = '';
			await load(true);
		} catch {
			// The store reports the error.
		}
	}

	function insertFieldReference(label: string): void {
		newFieldExpression = `${newFieldExpression}{${label}}`;
	}

	async function renameCustomField(field: {
		id: string;
		label: string;
		field_type: string;
		expression?: string;
	}): Promise<void> {
		const label = prompt('Field label', field.label)?.trim();
		if (!label) return;
		const patch: { label?: string; expression?: string } = {};
		if (label !== field.label) patch.label = label;
		if (field.field_type === 'formula') {
			const expression = prompt('Formula expression', field.expression ?? '')?.trim();
			if (expression === undefined) return;
			if (expression !== (field.expression ?? '')) patch.expression = expression;
		}
		if (Object.keys(patch).length === 0) return;
		try {
			await store.updateCustomField(field.id, patch);
			await load(true);
		} catch {
			// The store reports the error.
		}
	}

	async function removeCustomField(fieldId: string, label: string): Promise<void> {
		if (!confirm(`Delete the custom field “${label}” and all its card values?`)) return;
		try {
			await store.deleteCustomField(fieldId);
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

	async function persistChildMove(movedId: string): Promise<void> {
		if (!card) return;
		const target = moveTargetFor(childItems, movedId);
		if (!target || sameCardOrder(childItems, children)) {
			store.dragging = false;
			return;
		}
		try {
			await store.moveCard(movedId, { parent_id: card.id, ...target });
			await load(true);
		} catch {
			// The store reports the error and reloads.
		} finally {
			store.dragging = false;
		}
	}

	function handleChildConsider(event: CustomEvent<DndEvent<Card>>): void {
		childItems = event.detail.items;
		const { trigger, id, source } = event.detail.info;
		const containsMoved = childItems.some((item) => item.id === id);
		if (trigger === TRIGGERS.DRAG_STARTED) {
			store.dragging = true;
			return;
		}
		if (!containsMoved) return;
		store.dragging = true;
		if (source === SOURCES.KEYBOARD && trigger === TRIGGERS.DRAG_STOPPED) {
			void persistChildMove(id);
		}
	}

	function handleChildFinalize(event: CustomEvent<DndEvent<Card>>): void {
		childItems = event.detail.items;
		const { trigger, id, source } = event.detail.info;
		const containsMoved = childItems.some((item) => item.id === id);
		if (trigger === TRIGGERS.DROPPED_OUTSIDE_OF_ANY) {
			store.dragging = false;
			return;
		}
		if (!containsMoved) return;
		if (source === SOURCES.KEYBOARD) return;
		if (trigger !== TRIGGERS.DROPPED_INTO_ZONE && trigger !== TRIGGERS.DROPPED_INTO_ANOTHER) {
			store.dragging = false;
			return;
		}
		void persistChildMove(id);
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

	async function duplicateCard(): Promise<void> {
		if (!card || duplicating) return;
		duplicating = true;
		try {
			const clone = await store.cloneCard(card.id);
			await goto(`/b/${store.boardId}/c/${clone.id}`);
		} catch {
			// The store reports the error.
		} finally {
			duplicating = false;
		}
	}

	async function openCopy(): Promise<void> {
		copyOpen = true;
		const first = copyTargets[0];
		copyBoardId = first?.id ?? '';
		copyColumnId = '';
		copyColumns = [];
		if (copyBoardId) await loadCopyColumns(copyBoardId);
	}

	async function loadCopyColumns(boardId: string): Promise<void> {
		copyColumnId = '';
		copyColumns = [];
		if (!boardId) return;
		try {
			const response = await fetch(`/api/v1/boards/${boardId}/columns`, {
				credentials: 'include'
			});
			if (!response.ok) throw new Error(`Columns failed (${response.status})`);
			const data = (await response.json()) as { items?: { id: string; title: string }[] };
			copyColumns = data.items ?? [];
			copyColumnId = copyColumns[0]?.id ?? '';
		} catch (err) {
			fieldError = errorMessage(err);
		}
	}

	async function copyToBoard(): Promise<void> {
		if (!card || copying || !copyBoardId || !copyColumnId) return;
		copying = true;
		fieldError = null;
		try {
			const clone = await store.cloneCard(card.id, {
				target_board_id: copyBoardId,
				target_column_id: copyColumnId
			});
			toasts.push('Card copied to the selected board.', 'success');
			copyOpen = false;
			await goto(`/b/${copyBoardId}/c/${clone.id}`);
		} catch (err) {
			fieldError = errorMessage(err);
		} finally {
			copying = false;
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

	async function saveTemplate(event: SubmitEvent): Promise<void> {
		event.preventDefault();
		if (!card || savingTemplate) return;
		const name = templateName.trim() || card.title;
		savingTemplate = true;
		templateMessage = null;
		fieldError = null;
		try {
			await store.saveCardTemplate(card.id, name);
			templateName = '';
			templateMessage = `Saved “${name}”.`;
		} catch (err) {
			fieldError = err instanceof Error ? err.message : 'Could not save the template';
		} finally {
			savingTemplate = false;
		}
	}

	function close(): void {
		// Replace the card entry so Back returns to the previous page instead
		// of immediately reopening the modal.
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

<div
	class="modal"
	role="dialog"
	aria-modal="true"
	aria-labelledby="card-title"
	bind:this={modalElement}
>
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
		<header class="modal-head">
			<div class="title-wrap">
				<span class="eyebrow">{store.board?.name} / {columnTitle}</span>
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
			</div>
			<button type="button" class="icon-button close" aria-label="Close card" onclick={close}>
				<Icon name="close" size={18} />
			</button>
		</header>

		<div class="modal-scroll">
			<div class="modal-grid">
				<main class="main-column">
					<section class="section description-section">
						<label class="label" for="card-description">Description</label>
						<MentionTextarea
							bind:value={description}
							rows={5}
							maxlength={20000}
							placeholder="Add more detail…"
							ariaLabel="Card description"
							onblur={commitDescription}
						/>
						{#if descriptionLinks.length > 0}
							<p class="description-links">
								{#each descriptionLinks as link, index (index)}
									<a href={link.href} target="_blank" rel="noopener noreferrer external">
										{link.text}
									</a>
								{/each}
							</p>
						{/if}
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
									<span><MentionText text={item.text} /></span>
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
							<span class="progress-text">
								{children.length}
								{#if (card.descendant_estimate ?? 0) > 0}
									· {formatEstimate(card.descendant_estimate)} pt in subtasks
								{/if}
							</span>
						</div>
						<ul
							class="children"
							use:dndzone={{
								items: childItems,
								type: 'card',
								flipDurationMs: 120,
								dropTargetStyle: {},
								dropTargetClasses: ['dnd-drop-target'],
								delayTouchStart: true,
								centreDraggedOnCursor: true,
								dragDisabled: store.moving
							}}
							onconsider={handleChildConsider}
							onfinalize={handleChildFinalize}
						>
							{#each childItems as child (child.id)}
								<li class:done={child.done}>
									<span class="drag-handle" title="Drag to reorder or move" aria-hidden="true">
										<Icon name="drag" size={12} />
									</span>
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

					<CardComments {card} onChanged={() => load(true)} />
				</main>

				<aside class="side-column">
					<div class="quick-row">
						<button type="button" class="done-toggle" class:done={card.done} onclick={toggleDone}>
							<span class="done-box">
								{#if card.done}<Icon name="check" size={12} />{/if}
							</span>
							{card.done ? 'Completed' : 'Mark complete'}
						</button>
						<DueBadge {card} />
					</div>

					<section class="side-section">
						<span class="label">Assignees</span>
						{#if assignedIds.length > 0}
							<div class="assignee-chips">
								{#each assignedIds as userId (userId)}
									{@const member = store.member(userId)}
									<span class="assignee-chip">
										{member?.display_name ?? userId}
										<button
											type="button"
											aria-label={`Remove ${member?.display_name ?? 'assignee'}`}
											onclick={() => void removeAssignee(userId)}
										>
											×
										</button>
									</span>
								{/each}
							</div>
						{:else}
							<p class="muted">Unassigned</p>
						{/if}
						{#if unassignedMembers.length > 0}
							<select id="card-assignee" value="" aria-label="Add assignee" onchange={addAssignee}>
								<option value="">Add assignee…</option>
								{#each unassignedMembers as member (member.user_id)}
									<option value={member.user_id}>{member.display_name}</option>
								{/each}
							</select>
						{/if}
					</section>

					<section class="side-section side-grid">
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
								<input
									id="card-due"
									type="datetime-local"
									bind:value={dueValue}
									onchange={commitDue}
								/>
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
							{#if (card.descendant_estimate ?? 0) > 0}
								<p class="rollup-note">
									Sub-cards: +{formatEstimate(card.descendant_estimate)} pt · Total
									{formatEstimate((card.estimate ?? 0) + card.descendant_estimate)} pt
								</p>
							{/if}
						</div>

						<div>
							{#if !isSubCard}
								<label class="label" for="card-column">Column</label>
								<select id="card-column" value={card.column_id ?? ''} onchange={moveToColumn}>
									{#each store.columns as column (column.id)}
										<option value={column.id}>{column.title}</option>
									{/each}
								</select>
							{:else}
								<div class="subcard-note">
									<span class="label">Placement</span>
									<p>Sub-card follows its parent card's column.</p>
								</div>
							{/if}
						</div>
					</section>

					<section class="side-section">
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

					<section class="side-section">
						<span class="label">Custom fields</span>
						{#each store.customFields as field (field.id)}
							<div class="custom-field-row">
								<label class="custom-field-label" for={`field-${field.id}`}>
									{field.label}{#if field.required}
										*{/if}
									{#if field.field_type === 'formula'}
										<small title={field.expression ?? ''}> = {field.expression}</small>
									{/if}
								</label>
								<div class="inline">
									<input
										id={`field-${field.id}`}
										type={field.field_type === 'number' ? 'number' : 'text'}
										step={field.field_type === 'number' ? 'any' : undefined}
										value={card.custom_field_values?.[field.id] ?? ''}
										placeholder={field.field_type === 'formula'
											? 'Calculated'
											: field.field_type === 'number'
												? 'Number'
												: 'Text'}
										readonly={field.field_type === 'formula'}
										aria-readonly={field.field_type === 'formula'}
										onchange={(event) =>
											void setCustomFieldValue(field.id, event.currentTarget.value)}
									/>
									<button
										type="button"
										class="icon-button"
										aria-label={`Rename ${field.label}`}
										onclick={() => void renameCustomField(field)}
									>
										<Icon name="edit" size={13} />
									</button>
									<button
										type="button"
										class="icon-button"
										aria-label={`Delete ${field.label}`}
										onclick={() => void removeCustomField(field.id, field.label)}
									>
										<Icon name="trash" size={13} />
									</button>
								</div>
							</div>
						{/each}
						<form class="tag-form" onsubmit={addCustomField}>
							<input
								bind:value={newFieldLabel}
								placeholder="New field label"
								aria-label="New field label"
								maxlength="100"
							/>
							<select bind:value={newFieldType} aria-label="New field type">
								<option value="text">Text</option>
								<option value="number">Number</option>
								<option value="formula">Formula</option>
							</select>
							<button type="submit" class="small">Add field</button>
						</form>
						{#if newFieldType === 'formula'}
							<div class="formula-builder">
								<input
									bind:value={newFieldExpression}
									placeholder={'{Prezzo} * {Quantita}'}
									aria-label="Formula expression"
									maxlength="500"
								/>
								<div class="field-refs">
									{#each store.customFields.filter((item) => item.field_type !== 'formula') as item (item.id)}
										<button type="button" onclick={() => insertFieldReference(item.label)}>
											{item.label}
										</button>
									{/each}
								</div>
							</div>
						{/if}
					</section>

					<section class="side-section">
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

					<section class="side-section">
						<span class="label">Template</span>
						<form class="tag-form" onsubmit={saveTemplate}>
							<input
								bind:value={templateName}
								placeholder="Template name"
								maxlength="80"
								aria-label="Template name"
							/>
							<button type="submit" class="small" disabled={savingTemplate}>
								{savingTemplate ? 'Saving…' : 'Save as template'}
							</button>
						</form>
						{#if templateMessage}<p class="muted">{templateMessage}</p>{/if}
					</section>

					<section class="side-section danger-zone">
						<span class="label">Danger zone</span>
						<div class="danger-actions">
							<button
								type="button"
								class="copy-button"
								disabled={duplicating}
								onclick={duplicateCard}
							>
								<Icon name="copy" size={15} />
								{duplicating ? 'Duplicating…' : 'Duplicate'}
							</button>
							<button
								type="button"
								class="copy-button"
								disabled={copyTargets.length === 0}
								title={copyTargets.length === 0
									? 'No other boards available'
									: 'Copy to another board'}
								onclick={() => void openCopy()}
							>
								<Icon name="copy" size={15} /> Copy to board…
							</button>
							<button type="button" class="danger-button" onclick={removeCard}>
								<Icon name="trash" size={15} /> Delete card
							</button>
						</div>
						{#if copyOpen}
							<form
								class="tag-form copy-form"
								onsubmit={(event) => {
									event.preventDefault();
									void copyToBoard();
								}}
							>
								<select
									aria-label="Destination board"
									bind:value={copyBoardId}
									onchange={(event) => void loadCopyColumns(event.currentTarget.value)}
								>
									{#each copyTargets as target (target.id)}
										<option value={target.id}>{target.name}</option>
									{/each}
								</select>
								<select aria-label="Destination column" bind:value={copyColumnId}>
									{#each copyColumns as column (column.id)}
										<option value={column.id}>{column.title}</option>
									{/each}
								</select>
								<div class="copy-actions">
									<button type="submit" class="small" disabled={copying || !copyColumnId}>
										{copying ? 'Copying…' : 'Copy'}
									</button>
									<button type="button" class="small" onclick={() => (copyOpen = false)}>
										Cancel
									</button>
								</div>
							</form>
						{/if}
					</section>
				</aside>
			</div>
		</div>
	{/if}
</div>

<style>
	.backdrop {
		position: fixed;
		z-index: 60;
		inset: 0;
		border: 0;
		background: color-mix(in srgb, var(--lacard-shadow-color) 42%, transparent);
		backdrop-filter: blur(1px);
	}

	.modal {
		position: fixed;
		z-index: 61;
		inset: 0;
		display: flex;
		flex-direction: column;
		width: min(980px, calc(100vw - 32px));
		max-height: min(90vh, 920px);
		height: fit-content;
		margin: auto;
		border: 1px solid var(--lacard-border-strong);
		border-radius: 16px;
		background: var(--container-backdrop-color);
		box-shadow: 0 30px 90px color-mix(in srgb, var(--lacard-shadow-color) 45%, transparent);
		overflow: hidden;
	}

	.modal-head {
		display: flex;
		align-items: flex-start;
		gap: 12px;
		padding: 18px 22px 14px;
		border-bottom: 1px solid var(--lacard-border);
	}

	.title-wrap {
		flex: 1;
		min-width: 0;
	}

	.eyebrow {
		display: block;
		font-size: 0.64rem;
		font-weight: 600;
		letter-spacing: 0.12em;
		text-transform: uppercase;
		opacity: 0.45;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}

	.title-input {
		width: 100%;
		margin-top: 2px;
		padding: 4px 6px;
		border: 1px solid transparent;
		border-radius: 7px;
		background: transparent;
		font-size: 1.5rem;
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

	.modal-scroll {
		overflow-y: auto;
		min-height: 0;
	}

	.modal-grid {
		display: grid;
		grid-template-columns: minmax(0, 1fr) 310px;
		gap: 26px;
		padding: 4px 22px 24px;
	}

	.main-column {
		min-width: 0;
	}

	.side-column {
		display: flex;
		flex-direction: column;
		min-width: 0;
		padding-left: 20px;
		border-left: 1px solid var(--lacard-border);
	}

	.assignee-chips {
		display: flex;
		flex-wrap: wrap;
		gap: 5px;
		margin-bottom: 5px;
	}

	.assignee-chip {
		display: inline-flex;
		align-items: center;
		gap: 4px;
		padding: 2px 7px;
		border: 1px solid var(--lacard-border);
		border-radius: 999px;
		background: var(--lacard-hover);
		font-size: 0.72rem;
	}

	.assignee-chip button {
		display: inline-grid;
		place-items: center;
		width: 15px;
		height: 15px;
		padding: 0;
		border: 0;
		border-radius: 50%;
		background: transparent;
		color: inherit;
		line-height: 1;
	}

	.assignee-chip button:hover {
		background: var(--lacard-border);
	}

	.formula-builder {
		display: flex;
		flex-direction: column;
		gap: 5px;
		margin-top: 6px;
	}

	.formula-builder input {
		width: 100%;
		font-size: 0.75rem;
	}

	.field-refs {
		display: flex;
		flex-wrap: wrap;
		gap: 4px;
	}

	.field-refs button {
		padding: 2px 6px;
		border: 1px solid var(--lacard-border);
		border-radius: 999px;
		background: transparent;
		color: inherit;
		font-size: 0.68rem;
	}

	.field-refs button:hover {
		background: var(--lacard-hover);
	}

	.side-section {
		display: flex;
		flex-direction: column;
		gap: 2px;
		padding: 13px 0;
		border-bottom: 1px solid var(--lacard-border);
	}

	.side-section:last-child {
		border-bottom: 0;
	}

	.side-grid {
		gap: 14px;
	}

	.rollup-note {
		margin: 7px 0 0;
		font-size: 0.7rem;
		line-height: 1.4;
		opacity: 0.6;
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
		background: var(--alert-success-color);
		border-color: transparent;
		color: var(--lacard-on-color);
	}

	.section {
		padding: 16px 0;
		border-bottom: 1px solid var(--lacard-border);
	}

	.section:last-child {
		border-bottom: 0;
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
	.side-section input:not([type='checkbox']):not([type='color']),
	.side-section select {
		width: 100%;
	}

	.section textarea {
		resize: vertical;
		min-height: 110px;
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
		color: var(--alert-error-color);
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

	.custom-field-row {
		display: flex;
		flex-direction: column;
		gap: 4px;
		margin-bottom: 8px;
	}

	.custom-field-label {
		font-size: 0.72rem;
		opacity: 0.65;
	}

	.tag-form select {
		min-height: 34px;
		max-width: 100px;
		font-size: 0.74rem;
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
		background: var(--alert-success-color);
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
	.children:global(.dnd-drop-target) {
		outline: 2px dashed var(--border-focus-color);
		outline-offset: -2px;
		background: color-mix(in srgb, var(--element-active-color) 8%, transparent);
	}

	.children li.done a {
		text-decoration: line-through;
		opacity: 0.5;
	}

	.children .drag-handle {
		display: inline-grid;
		place-items: center;
		width: 22px;
		height: 22px;
		padding: 0;
		border: 0;
		border-radius: 5px;
		background: transparent;
		color: var(--lacard-muted);
		cursor: grab;
		opacity: 0.6;
		flex: none;
	}

	.children .drag-handle:hover,
	.children .drag-handle:focus-visible {
		background: var(--lacard-hover);
		color: var(--lacard-text);
		opacity: 1;
	}

	.checklist input,
	.children input {
		width: 16px;
		height: 16px;
		accent-color: var(--alert-success-color);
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

	.copy-form {
		flex-direction: column;
		align-items: stretch;
		margin-top: 8px;
	}

	.copy-actions {
		display: flex;
		gap: 6px;
	}

	.danger-actions {
		display: flex;
		flex-direction: column;
		gap: 6px;
	}

	.copy-button {
		display: inline-flex;
		align-items: center;
		gap: 6px;
		padding: 7px 10px;
		border: 1px solid var(--lacard-border);
		border-radius: 7px;
		background: transparent;
		color: inherit;
		font-size: 0.76rem;
	}

	.copy-button:hover {
		background: var(--lacard-hover);
	}

	.danger-button {
		display: inline-flex;
		align-items: center;
		gap: 6px;
		padding: 7px 10px;
		border: 1px solid color-mix(in srgb, var(--alert-error-color) 45%, transparent);
		border-radius: 7px;
		background: transparent;
		color: var(--alert-error-color);
		font-size: 0.76rem;
	}

	.danger-button:hover {
		background: color-mix(in srgb, var(--alert-error-color) 10%, transparent);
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

	@media (max-width: 820px) {
		.modal {
			width: calc(100vw - 16px);
			max-height: 94vh;
			border-radius: 12px;
		}

		.modal-head {
			padding: 14px 14px 10px;
		}

		.title-input {
			font-size: 1.25rem;
		}

		.modal-grid {
			grid-template-columns: minmax(0, 1fr);
			gap: 0;
			padding: 0 14px 20px;
		}

		.side-column {
			padding-left: 0;
			border-left: 0;
			border-top: 1px solid var(--lacard-border);
		}

		.quick-row {
			padding-top: 12px;
		}
	}

	@media (max-width: 620px) {
		.modal-head {
			padding: 12px 12px 8px;
		}

		.modal-grid {
			padding: 0 12px 18px;
		}
	}

	.description-links {
		display: flex;
		flex-wrap: wrap;
		gap: 4px 12px;
		margin: 6px 0 0;
		font-size: 0.72rem;
	}

	.description-links a {
		overflow-wrap: anywhere;
	}
</style>
