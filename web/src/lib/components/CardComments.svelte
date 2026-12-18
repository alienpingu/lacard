<script lang="ts">
	import { getContext } from 'svelte';

	import type { Card, Comment } from '$lib/api/types';
	import type { BoardStore } from '$lib/stores/board.svelte';
	import { session } from '$lib/stores/session.svelte';
	import { formatRelative } from '$lib/utils/date';

	import Avatar from './Avatar.svelte';
	import Icon from './Icon.svelte';
	import MentionText from './MentionText.svelte';
	import MentionTextarea from './MentionTextarea.svelte';

	let {
		card,
		onChanged
	}: {
		card: Card;
		onChanged: () => Promise<void>;
	} = $props();

	const store = getContext<BoardStore>('board');
	const comments = $derived(card.comments ?? []);
	const canModerate = $derived(store.board?.role === 'owner');

	let newBody = $state('');
	let editingId = $state<string | null>(null);
	let draft = $state('');
	let submitting = $state(false);

	function canEdit(comment: Comment): boolean {
		return canModerate || comment.author_id === session.user?.id;
	}

	async function addComment(event: SubmitEvent): Promise<void> {
		event.preventDefault();
		const body = newBody.trim();
		if (!body || submitting) return;
		submitting = true;
		try {
			await store.addComment(card.id, body);
			newBody = '';
			await onChanged();
		} catch {
			// The store reports the error.
		} finally {
			submitting = false;
		}
	}

	function startEdit(comment: Comment): void {
		editingId = comment.id;
		draft = comment.body;
	}

	function cancelEdit(): void {
		editingId = null;
		draft = '';
	}

	async function saveEdit(comment: Comment): Promise<void> {
		const body = draft.trim();
		if (!body || submitting) return;
		submitting = true;
		try {
			await store.updateComment(comment.id, { body });
			cancelEdit();
			await onChanged();
		} catch {
			// The store reports the error.
		} finally {
			submitting = false;
		}
	}

	async function removeComment(comment: Comment): Promise<void> {
		if (!confirm('Delete this comment?')) return;
		try {
			await store.deleteComment(comment.id);
			await onChanged();
		} catch {
			// The store reports the error.
		}
	}
</script>

<section class="comments-section" aria-labelledby="card-comments-heading">
	<div class="section-head">
		<h3 id="card-comments-heading"><Icon name="comment" size={15} /> Comments</h3>
		<span class="count">{comments.length}</span>
	</div>

	<ul class="comments">
		{#each comments as comment (comment.id)}
			<li class="comment">
				<Avatar
					name={comment.author_name}
					imageUrl={comment.author_avatar_url ?? ''}
					size={28}
					title={comment.author_email}
				/>
				<div class="comment-body">
					<div class="comment-head">
						<span class="author">{comment.author_name}</span>
						<span class="when" title={new Date(comment.created_at).toLocaleString()}>
							{formatRelative(comment.created_at)}
						</span>
						{#if comment.updated_at !== comment.created_at}
							<span class="edited" title={new Date(comment.updated_at).toLocaleString()}>
								edited
							</span>
						{/if}
						{#if canEdit(comment) && editingId !== comment.id}
							<span class="comment-actions">
								<button
									type="button"
									class="icon-button tiny"
									aria-label="Edit comment"
									onclick={() => startEdit(comment)}
								>
									<Icon name="edit" size={13} />
								</button>
								<button
									type="button"
									class="icon-button tiny"
									aria-label="Delete comment"
									onclick={() => removeComment(comment)}
								>
									<Icon name="trash" size={13} />
								</button>
							</span>
						{/if}
					</div>
					{#if editingId === comment.id}
						<form
							class="edit-form"
							onsubmit={(event) => {
								event.preventDefault();
								void saveEdit(comment);
							}}
						>
							<MentionTextarea
								bind:value={draft}
								rows={3}
								maxlength={10000}
								ariaLabel="Edit comment"
							/>
							<div class="edit-actions">
								<button type="submit" class="small primary" disabled={submitting}>Save</button>
								<button type="button" class="small" onclick={cancelEdit}>Cancel</button>
							</div>
						</form>
					{:else}
						<p class="body"><MentionText text={comment.body} /></p>
					{/if}
				</div>
			</li>
		{/each}
	</ul>

	{#if comments.length === 0}
		<p class="muted">No comments yet. Start the conversation below.</p>
	{/if}

	<form class="composer" onsubmit={addComment}>
		<MentionTextarea
			bind:value={newBody}
			rows={3}
			maxlength={10000}
			placeholder="Write a comment…"
			ariaLabel="New comment"
		/>
		<div class="composer-actions">
			<span class="hint">Plain text · {newBody.length}/10000</span>
			<button type="submit" class="small primary" disabled={submitting || newBody.trim() === ''}>
				<Icon name="send" size={13} /> Comment
			</button>
		</div>
	</form>
</section>

<style>
	.comments-section {
		padding: 16px 0;
		border-top: 1px solid var(--lacard-border);
	}

	.section-head {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 10px;
		margin-bottom: 10px;
	}

	.section-head h3 {
		display: inline-flex;
		align-items: center;
		gap: 6px;
		margin: 0;
		font-size: 0.78rem;
		font-weight: 600;
		letter-spacing: 0.04em;
		text-transform: uppercase;
		opacity: 0.7;
	}

	.count {
		padding: 1px 7px;
		border-radius: 999px;
		background: var(--lacard-hover);
		font-size: 0.68rem;
		opacity: 0.65;
	}

	.comments {
		display: flex;
		flex-direction: column;
		gap: 4px;
		margin: 0;
		padding: 0;
		list-style: none;
	}

	.comment {
		display: flex;
		gap: 9px;
		padding: 8px 6px;
		border-radius: 8px;
	}

	.comment:hover {
		background: color-mix(in srgb, var(--lacard-hover) 70%, transparent);
	}

	.comment-body {
		flex: 1;
		min-width: 0;
	}

	.comment-head {
		display: flex;
		align-items: baseline;
		flex-wrap: wrap;
		gap: 7px;
		margin-bottom: 3px;
	}

	.author {
		font-size: 0.8rem;
		font-weight: 600;
	}

	.when,
	.edited {
		font-size: 0.68rem;
		opacity: 0.5;
	}

	.comment-actions {
		display: inline-flex;
		gap: 1px;
		margin-left: auto;
		opacity: 0;
		transition: opacity 120ms ease;
	}

	.comment:hover .comment-actions,
	.comment:focus-within .comment-actions {
		opacity: 1;
	}

	.body {
		margin: 0;
		font-size: 0.82rem;
		line-height: 1.5;
		white-space: pre-wrap;
		overflow-wrap: anywhere;
	}

	.muted {
		margin: 0 0 10px;
		font-size: 0.78rem;
		opacity: 0.5;
	}

	.composer {
		margin-top: 10px;
		padding: 8px;
		border: 1px solid var(--lacard-border);
		border-radius: 10px;
		background: var(--lacard-surface);
	}

	.composer textarea,
	.edit-form textarea {
		width: 100%;
		resize: vertical;
		min-height: 70px;
		border: 0;
		background: transparent;
	}

	.composer-actions,
	.edit-actions {
		display: flex;
		align-items: center;
		justify-content: flex-end;
		gap: 6px;
	}

	.hint {
		margin-right: auto;
		font-size: 0.68rem;
		opacity: 0.45;
	}

	.small {
		display: inline-flex;
		align-items: center;
		gap: 5px;
		min-height: 30px;
		padding: 4px 10px;
		border: 1px solid var(--lacard-border);
		border-radius: 7px;
		background: transparent;
		color: inherit;
		font-size: 0.74rem;
	}

	.small.primary {
		background: var(--element-active-color);
		border-color: transparent;
		color: var(--container-backdrop-color);
		font-weight: 600;
	}

	.small:disabled {
		opacity: 0.45;
		cursor: default;
	}

	.icon-button {
		display: inline-grid;
		place-items: center;
		border: 1px solid transparent;
		border-radius: 6px;
		background: transparent;
		color: inherit;
	}

	.icon-button.tiny {
		width: 24px;
		height: 24px;
		opacity: 0.6;
	}

	.icon-button.tiny:hover {
		background: var(--lacard-hover);
		opacity: 1;
	}

	.edit-form {
		display: flex;
		flex-direction: column;
		gap: 4px;
	}

	.edit-form textarea {
		border: 1px solid var(--lacard-border);
		border-radius: 7px;
		background: var(--lacard-surface);
	}

	@media (max-width: 620px) {
		.comment-actions {
			opacity: 1;
		}
	}
</style>
