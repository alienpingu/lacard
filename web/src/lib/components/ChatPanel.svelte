<script lang="ts">
	import { onMount } from 'svelte';

	import type { ChatMessage, ChatPage } from '$lib/api/types';
	import type { BoardStore } from '$lib/stores/board.svelte';
	import { session } from '$lib/stores/session.svelte';
	import { formatRelative } from '$lib/utils/date';

	import Avatar from './Avatar.svelte';
	import Icon from './Icon.svelte';
	import MentionText from './MentionText.svelte';

	let { store }: { store: BoardStore } = $props();

	let open = $state(false);
	let loading = $state(false);
	let sending = $state(false);
	let error = $state<string | null>(null);
	let messages = $state<ChatMessage[]>([]);
	let hasMore = $state(false);
	let unread = $state(0);
	let draft = $state('');

	function endpoint(path: string): string {
		return `/api/v1/boards/${store.boardId}/chat${path}`;
	}

	async function load(before?: string): Promise<void> {
		loading = true;
		error = null;
		try {
			const suffix = before ? `?before=${before}&limit=50` : '?limit=50';
			const response = await fetch(endpoint(suffix), { credentials: 'include' });
			if (!response.ok) throw new Error(`Chat failed (${response.status})`);
			const page = (await response.json()) as ChatPage;
			messages = before ? [...page.messages, ...messages] : page.messages;
			hasMore = page.has_more;
			if (!before) {
				unread = page.unread;
				await markRead();
			}
		} catch (err) {
			error = err instanceof Error ? err.message : 'Chat unavailable';
		} finally {
			loading = false;
		}
	}

	async function markRead(): Promise<void> {
		unread = 0;
		await fetch(endpoint('/read'), { method: 'POST', credentials: 'include' }).catch(() => {});
	}

	async function toggle(): Promise<void> {
		open = !open;
		if (open) {
			await load();
		}
	}

	async function send(event: SubmitEvent): Promise<void> {
		event.preventDefault();
		const body = draft.trim();
		if (!body || sending) return;
		sending = true;
		error = null;
		try {
			const response = await fetch(endpoint(''), {
				method: 'POST',
				credentials: 'include',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify({ body })
			});
			if (!response.ok) throw new Error(`Send failed (${response.status})`);
			const message = (await response.json()) as ChatMessage;
			if (!messages.some((item) => item.id === message.id)) messages = [...messages, message];
			draft = '';
		} catch (err) {
			error = err instanceof Error ? err.message : 'Could not send';
		} finally {
			sending = false;
		}
	}

	onMount(() => () => (messages = []));

	$effect(() => {
		const message = store.lastChatMessage;
		if (!message || message.board_id !== store.boardId) return;
		if (messages.some((item) => item.id === message.id)) return;
		messages = [...messages, message];
		if (open) {
			void markRead();
		} else if (message.author_id !== session.user?.id) {
			unread += 1;
		}
	});
</script>

<div class="chat">
	<button type="button" class="chat-trigger" class:active={open} onclick={toggle}>
		<Icon name="comment" size={15} />
		Board chat
		{#if unread > 0}<span class="badge">{unread > 99 ? '99+' : unread}</span>{/if}
	</button>

	{#if open}
		<div class="drawer" role="dialog" aria-label="Board chat">
			<header>
				<div>
					<h2>Board chat</h2>
					<p>Visible to every member of this board.</p>
				</div>
				<button type="button" class="icon" aria-label="Close chat" onclick={toggle}>
					<Icon name="close" size={15} />
				</button>
			</header>

			{#if error}<p class="error" role="alert">{error}</p>{/if}

			<div class="messages">
				{#if hasMore}
					<button
						type="button"
						class="more"
						disabled={loading || messages.length === 0}
						onclick={() => load(messages[0]?.id)}
					>
						Load older
					</button>
				{/if}
				{#each messages as message (message.id)}
					<article class="message" class:mine={message.author_id === session.user?.id}>
						<Avatar name={message.author_name} size={26} title={message.author_email} />
						<div>
							<div class="meta">
								<strong>{message.author_name}</strong>
								<time title={new Date(message.created_at).toLocaleString()}>
									{formatRelative(message.created_at)}
								</time>
							</div>
							<p><MentionText text={message.body} /></p>
						</div>
					</article>
				{/each}
				{#if messages.length === 0 && !loading}
					<p class="empty">No messages yet. Say hello.</p>
				{/if}
				{#if loading}<p class="empty">Loading…</p>{/if}
			</div>

			<form class="composer" onsubmit={send}>
				<textarea
					bind:value={draft}
					rows="2"
					maxlength="4000"
					placeholder="Message the board"
					aria-label="Board chat message"></textarea>
				<button type="submit" class="send" disabled={sending || !draft.trim()}>
					<Icon name="send" size={14} />
				</button>
			</form>
		</div>
	{/if}
</div>

<style>
	.chat {
		position: relative;
	}

	.chat-trigger {
		display: inline-flex;
		align-items: center;
		gap: 6px;
		min-height: 32px;
		padding: 5px 11px;
		border: 1px solid var(--lacard-border);
		border-radius: 8px;
		background: transparent;
		color: inherit;
		font-size: 0.76rem;
	}

	.chat-trigger.active,
	.chat-trigger:hover {
		background: var(--lacard-hover);
	}

	.badge {
		display: inline-grid;
		place-items: center;
		min-width: 17px;
		height: 17px;
		padding: 0 4px;
		border-radius: 999px;
		background: var(--alert-error-color, #ff5630);
		color: #fff;
		font-size: 0.6rem;
	}

	.drawer {
		position: absolute;
		z-index: 55;
		top: calc(100% + 8px);
		right: 0;
		display: flex;
		flex-direction: column;
		width: min(370px, 92vw);
		max-height: min(560px, 72vh);
		border: 1px solid var(--lacard-border-strong);
		border-radius: 12px;
		background: var(--container-section-color);
		box-shadow: 0 20px 60px rgb(0 0 0 / 35%);
		overflow: hidden;
	}

	header {
		display: flex;
		align-items: flex-start;
		justify-content: space-between;
		gap: 10px;
		padding: 12px 14px;
		border-bottom: 1px solid var(--lacard-border);
	}

	h2 {
		margin: 0;
		font-size: 0.9rem;
	}

	header p {
		margin: 3px 0 0;
		font-size: 0.7rem;
		opacity: 0.55;
	}

	.icon {
		border: 0;
		background: transparent;
		color: inherit;
	}

	.messages {
		display: flex;
		flex-direction: column;
		gap: 8px;
		padding: 12px 14px;
		overflow-y: auto;
		min-height: 120px;
	}

	.message {
		display: flex;
		gap: 8px;
	}

	.message > div {
		min-width: 0;
	}

	.meta {
		display: flex;
		align-items: baseline;
		gap: 7px;
		font-size: 0.7rem;
	}

	.meta time {
		opacity: 0.45;
	}

	.message p {
		margin: 2px 0 0;
		font-size: 0.8rem;
		line-height: 1.45;
		white-space: pre-wrap;
		overflow-wrap: anywhere;
	}

	.message.mine p {
		color: var(--element-active-color);
	}

	.more {
		align-self: center;
		border: 0;
		background: transparent;
		color: inherit;
		font-size: 0.72rem;
		text-decoration: underline;
		opacity: 0.6;
	}

	.empty {
		margin: 0;
		font-size: 0.75rem;
		opacity: 0.5;
		text-align: center;
	}

	.error {
		margin: 8px 14px 0;
		font-size: 0.75rem;
		color: var(--alert-error-color, #ff5630);
	}

	.composer {
		display: flex;
		align-items: flex-end;
		gap: 6px;
		padding: 10px 12px;
		border-top: 1px solid var(--lacard-border);
	}

	.composer textarea {
		flex: 1;
		resize: none;
		font-size: 0.8rem;
	}

	.send {
		display: inline-grid;
		place-items: center;
		width: 34px;
		height: 34px;
		border: 0;
		border-radius: 8px;
		background: var(--element-active-color);
		color: var(--container-backdrop-color);
	}
</style>
