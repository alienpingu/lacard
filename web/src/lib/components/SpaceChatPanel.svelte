<script lang="ts">
	import { onMount, tick } from 'svelte';

	import type { ChatMessage, ChatPage, Member } from '$lib/api/types';
	import { onUserEvent } from '$lib/realtime/user';
	import { session } from '$lib/stores/session.svelte';
	import { formatRelative } from '$lib/utils/date';

	import Avatar from './Avatar.svelte';
	import Icon from './Icon.svelte';
	import MentionText from './MentionText.svelte';
	import MentionTextarea from './MentionTextarea.svelte';

	let { spaceId, members = [] }: { spaceId: string; members?: Member[] } = $props();

	let open = $state(false);
	let loading = $state(false);
	let sending = $state(false);
	let error = $state<string | null>(null);
	let messages = $state<ChatMessage[]>([]);
	let hasMore = $state(false);
	let unread = $state(0);
	let draft = $state('');
	let triggerButton: HTMLButtonElement | undefined = $state();
	let closeButton: HTMLButtonElement | undefined = $state();
	let messagesEl: HTMLDivElement | undefined = $state();
	let savedScroll = 0;
	let loadedSpace = '';
	const DRAFT_PREFIX = 'lacard-space-chat-draft:';

	function endpoint(path: string): string {
		return `/api/v1/spaces/${spaceId}/chat${path}`;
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

	function handleWindowKeydown(event: KeyboardEvent): void {
		if (open && event.key === 'Escape') {
			event.preventDefault();
			void toggle();
		}
	}

	async function toggle(): Promise<void> {
		if (open) {
			savedScroll = messagesEl?.scrollTop ?? savedScroll;
			open = false;
			triggerButton?.focus();
			return;
		}
		open = true;
		await load();
		await tick();
		if (messagesEl) {
			messagesEl.scrollTop = savedScroll > 0 ? savedScroll : messagesEl.scrollHeight;
		}
		closeButton?.focus();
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

	onMount(() => {
		const off = onUserEvent((event) => {
			if (event.type !== 'space.chat.message') return;
			const data = event.data as { space_id?: string; message?: ChatMessage } | undefined;
			if (data?.space_id !== spaceId || !data.message) return;
			const message = data.message;
			if (messages.some((item) => item.id === message.id)) return;
			messages = [...messages, message];
			if (open) {
				void markRead();
			} else if (message.author_id !== session.user?.id) {
				unread += 1;
			}
		});
		return () => {
			off();
			messages = [];
		};
	});

	$effect(() => {
		if (spaceId === loadedSpace) return;
		loadedSpace = spaceId;
		try {
			draft = sessionStorage.getItem(`${DRAFT_PREFIX}${spaceId}`) ?? '';
		} catch {
			draft = '';
		}
	});

	$effect(() => {
		const key = `${DRAFT_PREFIX}${spaceId}`;
		const value = draft;
		try {
			if (value.trim()) sessionStorage.setItem(key, value);
			else sessionStorage.removeItem(key);
		} catch {
			// Storage can be unavailable in private mode.
		}
	});
</script>

<div class="chat">
	<button
		type="button"
		class="chat-trigger"
		class:active={open}
		bind:this={triggerButton}
		onclick={toggle}
	>
		<span class="chat-trigger-visual">
			<Icon name="comment" size={15} />
			Space chat
			{#if unread > 0}<span class="badge">{unread > 99 ? '99+' : unread}</span>{/if}
		</span>
	</button>

	{#if open}
		<button
			type="button"
			class="backdrop"
			aria-label="Close space chat"
			tabindex="-1"
			onclick={toggle}
		></button>
		<div class="drawer" role="dialog" aria-modal="true" aria-label="Space chat">
			<header>
				<div>
					<h2>Space chat</h2>
					<p>Visible to every member of this space.</p>
				</div>
				<button
					type="button"
					class="icon"
					aria-label="Close chat"
					bind:this={closeButton}
					onclick={toggle}
				>
					<span class="icon-visual"><Icon name="close" size={15} /></span>
				</button>
			</header>

			{#if error}<p class="error" role="alert">{error}</p>{/if}

			<div class="messages" bind:this={messagesEl}>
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
						<Avatar
							name={message.author_name}
							imageUrl={message.author_avatar_url ?? ''}
							size={26}
							title={message.author_email}
						/>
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
				<MentionTextarea
					bind:value={draft}
					rows={2}
					maxlength={4000}
					placeholder="Message the space — type @ to tag a member"
					ariaLabel="Space chat message"
					{members}
					grow
					placement="top"
					resize="none"
					submitOnEnter
				/>
				<button
					type="submit"
					class="send"
					aria-label="Send message"
					disabled={sending || !draft.trim()}
				>
					<span class="send-icon"><Icon name="send" size={14} /></span>
				</button>
			</form>
		</div>
	{/if}
</div>

<svelte:window onkeydown={handleWindowKeydown} />

<style>
	.chat {
		position: relative;
	}

	.chat-trigger {
		display: inline-flex;
		align-items: center;
		justify-content: center;
		min-width: var(--ui-components-button-touch-target-size, 48px);
		min-height: var(--ui-components-button-touch-target-size, 48px);
		margin: -8px 0;
		padding: 0;
		border: 0;
		background: transparent;
		color: inherit;
	}

	.chat-trigger-visual {
		display: inline-flex;
		align-items: center;
		gap: 6px;
		min-height: var(--ui-components-button-visual-size, 32px);
		padding: 5px 11px;
		border: 1px solid var(--normal-enabled-border-color, var(--lacard-border));
		border-radius: 8px;
		background: transparent;
		font-size: 0.76rem;
		white-space: nowrap;
	}

	.chat-trigger.active .chat-trigger-visual,
	.chat-trigger:hover .chat-trigger-visual {
		background: var(--flat-hover-background-color, var(--lacard-hover));
	}

	.badge {
		display: inline-grid;
		place-items: center;
		min-width: 17px;
		height: 17px;
		padding: 0 4px;
		border-radius: 999px;
		background: var(--alert-error-color);
		color: var(--lacard-on-color);
		font-size: 0.6rem;
	}

	.backdrop {
		position: fixed;
		inset: 0;
		z-index: 90;
		margin: 0;
		padding: 0;
		border: 0;
		background: color-mix(in srgb, var(--lacard-shadow-color) 32%, transparent);
	}

	.drawer {
		position: fixed;
		z-index: 91;
		top: 0;
		right: 0;
		bottom: 0;
		display: flex;
		flex-direction: column;
		width: min(420px, 100vw);
		height: 100dvh;
		border-left: 1px solid var(--lacard-border-strong);
		background: var(--container-section-color);
		box-shadow: -20px 0 60px color-mix(in srgb, var(--lacard-shadow-color) 30%, transparent);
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
		display: inline-grid;
		place-items: center;
		min-width: var(--ui-components-button-touch-target-size, 48px);
		min-height: var(--ui-components-button-touch-target-size, 48px);
		margin: -8px -8px -8px 0;
		padding: 0;
		border: 0;
		background: transparent;
		color: inherit;
	}

	.icon-visual {
		display: inline-grid;
		place-items: center;
		width: var(--ui-components-icon-button-visual-target-size, 32px);
		height: var(--ui-components-icon-button-visual-target-size, 32px);
		border-radius: 8px;
	}

	.icon:hover .icon-visual {
		background: var(--flat-hover-background-color, var(--lacard-hover));
	}

	.messages {
		display: flex;
		flex: 1;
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
		color: var(--alert-error-color);
	}

	.composer {
		display: flex;
		align-items: flex-end;
		gap: 6px;
		padding: 10px 12px;
		border-top: 1px solid var(--lacard-border);
	}

	.send {
		display: inline-grid;
		place-items: center;
		flex: none;
		width: var(--ui-components-button-touch-target-size, 48px);
		height: var(--ui-components-button-touch-target-size, 48px);
		padding: 0;
		border: 0;
		background: transparent;
		color: inherit;
	}

	.send-icon {
		display: inline-grid;
		place-items: center;
		width: var(--ui-components-button-visual-size, 32px);
		height: var(--ui-components-button-visual-size, 32px);
		border-radius: 8px;
		background: var(--raised-enabled-background-color, var(--lacard-accent));
		color: var(--on-raised-active-color, var(--lacard-on-accent));
		transition: background 120ms ease;
	}

	.send:hover:not(:disabled) .send-icon {
		background: var(--raised-hover-background-color, var(--lacard-accent-hover));
	}

	.send:disabled {
		cursor: default;
	}

	.send:disabled .send-icon {
		border: 1px solid var(--raised-disabled-border-color, var(--lacard-border));
		background: var(--raised-disabled-background-color, transparent);
		color: var(--on-raised-disabled-color, var(--lacard-muted));
	}

	.send:focus-visible {
		outline: none;
	}

	.send:focus-visible .send-icon {
		outline: 2px solid var(--border-focus-color, var(--lacard-focus));
		outline-offset: 2px;
	}
</style>
