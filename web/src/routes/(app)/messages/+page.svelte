<script lang="ts">
	import { onMount } from 'svelte';

	import type { ChatMessage, ChatPage, DMConversation } from '$lib/api/types';
	import { onUserEvent } from '$lib/realtime/user';
	import { session } from '$lib/stores/session.svelte';
	import { formatRelative } from '$lib/utils/date';

	import Avatar from '$lib/components/Avatar.svelte';
	import Icon from '$lib/components/Icon.svelte';
	import Spinner from '$lib/components/Spinner.svelte';

	let conversations = $state<DMConversation[]>([]);
	let selected = $state<DMConversation | null>(null);
	let messages = $state<ChatMessage[]>([]);
	let loading = $state(true);
	let loadingMessages = $state(false);
	let sending = $state(false);
	let error = $state<string | null>(null);
	let draft = $state('');
	let newEmail = $state('');
	let starting = $state(false);

	onMount(() => {
		void loadConversations();
		const off = onUserEvent((event) => {
			if (event.type !== 'dm.message') return;
			const data = event.data as { conversation_id?: string; message?: ChatMessage } | undefined;
			const conversationId = data?.conversation_id;
			const message = data?.message;
			if (selected?.id === conversationId && conversationId && message) {
				if (!messages.some((item) => item.id === message.id)) {
					messages = [...messages, message];
					void markRead(conversationId);
				}
			}
			void loadConversations();
		});
		return off;
	});

	async function loadConversations(): Promise<void> {
		loading = true;
		error = null;
		try {
			const response = await fetch('/api/v1/dm', { credentials: 'include' });
			if (!response.ok) throw new Error(`Conversations failed (${response.status})`);
			const data = (await response.json()) as { items: DMConversation[] };
			conversations = data.items ?? [];
		} catch (err) {
			error = err instanceof Error ? err.message : 'Could not load conversations';
		} finally {
			loading = false;
		}
	}

	async function select(conversation: DMConversation): Promise<void> {
		selected = conversation;
		loadingMessages = true;
		error = null;
		try {
			const response = await fetch(`/api/v1/dm/${conversation.id}/messages?limit=50`, {
				credentials: 'include'
			});
			if (!response.ok) throw new Error(`Messages failed (${response.status})`);
			const page = (await response.json()) as ChatPage;
			messages = page.messages;
			await markRead(conversation.id);
			conversation.unread = 0;
		} catch (err) {
			error = err instanceof Error ? err.message : 'Could not load messages';
		} finally {
			loadingMessages = false;
		}
	}

	async function markRead(conversationId: string): Promise<void> {
		await fetch(`/api/v1/dm/${conversationId}/read`, {
			method: 'POST',
			credentials: 'include'
		}).catch(() => {});
	}

	async function startConversation(event: SubmitEvent): Promise<void> {
		event.preventDefault();
		const email = newEmail.trim();
		if (!email || starting) return;
		starting = true;
		error = null;
		try {
			const response = await fetch('/api/v1/dm', {
				method: 'POST',
				credentials: 'include',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify({ email })
			});
			if (!response.ok) throw new Error(`Open conversation failed (${response.status})`);
			const conversation = (await response.json()) as DMConversation;
			newEmail = '';
			await loadConversations();
			await select(conversation);
		} catch (err) {
			error = err instanceof Error ? err.message : 'Could not open conversation';
		} finally {
			starting = false;
		}
	}

	async function send(event: SubmitEvent): Promise<void> {
		event.preventDefault();
		const body = draft.trim();
		if (!body || sending || !selected) return;
		sending = true;
		error = null;
		try {
			const response = await fetch(`/api/v1/dm/${selected.id}/messages`, {
				method: 'POST',
				credentials: 'include',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify({ body })
			});
			if (!response.ok) throw new Error(`Send failed (${response.status})`);
			const message = (await response.json()) as ChatMessage;
			if (!messages.some((item) => item.id === message.id)) messages = [...messages, message];
			draft = '';
			await loadConversations();
		} catch (err) {
			error = err instanceof Error ? err.message : 'Could not send';
		} finally {
			sending = false;
		}
	}
</script>

<svelte:head>
	<title>Messages · LaCard</title>
</svelte:head>

<div class="messages-page">
	<aside class="inbox">
		<header>
			<h1>Messages</h1>
		</header>

		<form class="new-dm" onsubmit={startConversation}>
			<input
				type="email"
				bind:value={newEmail}
				placeholder="Start a DM by email"
				aria-label="Start a direct message by email"
				maxlength="320"
			/>
			<button type="submit" disabled={starting || !newEmail.trim()}>
				<Icon name="plus" size={14} />
			</button>
		</form>

		{#if loading}
			<div class="state"><Spinner /><span>Loading…</span></div>
		{:else if conversations.length === 0}
			<p class="empty">No direct messages yet.</p>
		{:else}
			<nav>
				{#each conversations as conversation (conversation.id)}
					<button
						type="button"
						class="conversation"
						class:active={selected?.id === conversation.id}
						onclick={() => select(conversation)}
					>
						<Avatar name={conversation.peer_name} size={32} title={conversation.peer_email} />
						<span class="meta">
							<span class="name">{conversation.peer_name}</span>
							<span class="time">{formatRelative(conversation.updated_at)}</span>
						</span>
						{#if conversation.unread > 0}<span class="badge">{conversation.unread}</span>{/if}
					</button>
				{/each}
			</nav>
		{/if}
	</aside>

	<section class="thread">
		{#if selected}
			<header>
				<Avatar name={selected.peer_name} size={30} title={selected.peer_email} />
				<div>
					<h2>{selected.peer_name}</h2>
					<p>{selected.peer_email}</p>
				</div>
			</header>

			<div class="messages">
				{#if loadingMessages}<p class="empty">Loading…</p>{/if}
				{#each messages as message (message.id)}
					<article class="message" class:mine={message.author_id === session.user?.id}>
						<div>
							<div class="meta">
								<strong>{message.author_name}</strong>
								<time title={new Date(message.created_at).toLocaleString()}>
									{formatRelative(message.created_at)}
								</time>
							</div>
							<p>{message.body}</p>
						</div>
					</article>
				{/each}
				{#if messages.length === 0 && !loadingMessages}
					<p class="empty">No messages yet.</p>
				{/if}
			</div>

			<form class="composer" onsubmit={send}>
				<textarea
					bind:value={draft}
					rows="2"
					maxlength="4000"
					placeholder={`Message ${selected.peer_name}`}
					aria-label="Direct message"></textarea>
				<button type="submit" disabled={sending || !draft.trim()}>
					<Icon name="send" size={14} />
				</button>
			</form>
		{:else}
			<div class="state">
				<Icon name="comment" size={26} />
				<p>Choose a conversation or start one by email.</p>
			</div>
		{/if}
		{#if error}<p class="error" role="alert">{error}</p>{/if}
	</section>
</div>

<style>
	.messages-page {
		display: grid;
		grid-template-columns: 300px minmax(0, 1fr);
		gap: 0;
		height: 100%;
		min-height: 0;
	}

	.inbox {
		display: flex;
		flex-direction: column;
		min-height: 0;
		border-right: 1px solid var(--lacard-border);
	}

	.inbox header {
		padding: 22px 18px 10px;
	}

	h1 {
		margin: 0;
		font-size: 1.35rem;
		letter-spacing: -0.03em;
	}

	.new-dm {
		display: flex;
		gap: 6px;
		padding: 0 14px 12px;
	}

	.new-dm input {
		flex: 1;
		min-width: 0;
	}

	.new-dm button {
		display: inline-grid;
		place-items: center;
		width: 34px;
		border: 1px solid var(--lacard-border);
		border-radius: 7px;
		background: transparent;
		color: inherit;
	}

	nav {
		display: flex;
		flex-direction: column;
		gap: 2px;
		padding: 0 8px 11px;
		overflow-y: auto;
	}

	.conversation {
		display: flex;
		align-items: center;
		gap: 9px;
		padding: 8px;
		border: 0;
		border-radius: 9px;
		background: transparent;
		color: inherit;
		text-align: left;
	}

	.conversation:hover {
		background: var(--lacard-hover);
	}

	.conversation.active {
		background: color-mix(in srgb, var(--element-active-color) 12%, transparent);
	}

	.meta .name {
		display: block;
		font-size: 0.8rem;
		font-weight: 600;
	}

	.meta .time {
		display: block;
		font-size: 0.68rem;
		opacity: 0.45;
	}

	.meta {
		flex: 1;
		min-width: 0;
	}

	.badge {
		display: inline-grid;
		place-items: center;
		min-width: 18px;
		height: 18px;
		padding: 0 4px;
		border-radius: 999px;
		background: var(--alert-error-color, #ff5630);
		color: #fff;
		font-size: 0.62rem;
	}

	.thread {
		display: flex;
		flex-direction: column;
		min-height: 0;
	}

	.thread > header {
		display: flex;
		align-items: center;
		gap: 10px;
		padding: 16px 20px;
		border-bottom: 1px solid var(--lacard-border);
	}

	.thread h2 {
		margin: 0;
		font-size: 0.95rem;
	}

	.thread header p {
		margin: 2px 0 0;
		font-size: 0.7rem;
		opacity: 0.5;
	}

	.messages {
		flex: 1;
		display: flex;
		flex-direction: column;
		gap: 9px;
		padding: 18px 22px;
		overflow-y: auto;
	}

	.message {
		display: flex;
		justify-content: flex-start;
	}

	.message > div {
		max-width: min(70ch, 76%);
		padding: 8px 11px;
		border: 1px solid var(--lacard-border);
		border-radius: 10px;
		background: var(--lacard-surface);
	}

	.message.mine {
		justify-content: flex-end;
	}

	.message.mine > div {
		background: color-mix(in srgb, var(--element-active-color) 10%, var(--lacard-surface));
		border-color: color-mix(in srgb, var(--element-active-color) 30%, transparent);
	}

	.message .meta {
		display: flex;
		align-items: baseline;
		gap: 7px;
		font-size: 0.68rem;
	}

	.message .meta time {
		opacity: 0.45;
	}

	.message p {
		margin: 3px 0 0;
		font-size: 0.82rem;
		line-height: 1.45;
		white-space: pre-wrap;
		overflow-wrap: anywhere;
	}

	.composer {
		display: flex;
		align-items: flex-end;
		gap: 7px;
		padding: 12px 18px 16px;
		border-top: 1px solid var(--lacard-border);
	}

	.composer textarea {
		flex: 1;
		resize: none;
	}

	.composer button {
		display: inline-grid;
		place-items: center;
		width: 38px;
		height: 38px;
		border: 0;
		border-radius: 8px;
		background: var(--element-active-color);
		color: var(--container-backdrop-color);
	}

	.state,
	.empty {
		display: flex;
		align-items: center;
		justify-content: center;
		gap: 8px;
		padding: 24px;
		font-size: 0.8rem;
		opacity: 0.55;
	}

	.state {
		flex: 1;
		flex-direction: column;
	}

	.error {
		margin: 0;
		padding: 8px 18px;
		color: var(--alert-error-color, #ff5630);
		font-size: 0.78rem;
	}

	@media (max-width: 820px) {
		.messages-page {
			grid-template-columns: 1fr;
		}

		.inbox {
			border-right: 0;
			border-bottom: 1px solid var(--lacard-border);
		}
	}
</style>
