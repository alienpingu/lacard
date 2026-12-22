<script lang="ts">
	import { onMount, tick } from 'svelte';

	import type { Notification, NotificationKind } from '$lib/api/types';
	import { onUserEvent } from '$lib/realtime/user';
	import { formatRelative } from '$lib/utils/date';

	import Icon from './Icon.svelte';

	let open = $state(false);
	let loading = $state(false);
	let items = $state<Notification[]>([]);
	let unread = $state(0);
	let error = $state<string | null>(null);
	let trigger: HTMLButtonElement | undefined = $state();
	let panel: HTMLDivElement | undefined = $state();
	let closeButton: HTMLButtonElement | undefined = $state();

	function portal(node: HTMLElement) {
		document.body.appendChild(node);
		return {
			destroy() {
				node.remove();
			}
		};
	}

	function positionPanel(): void {
		if (!trigger || !panel) return;
		const triggerBox = trigger.getBoundingClientRect();
		const panelBox = panel.getBoundingClientRect();
		const width = panelBox.width || Math.min(360, window.innerWidth - 16);
		const height = panelBox.height || 320;
		const gap = 8;
		const margin = 8;
		const left = Math.min(
			Math.max(margin, triggerBox.right - width),
			Math.max(margin, window.innerWidth - width - margin)
		);
		let top = triggerBox.bottom + gap;
		if (top + height > window.innerHeight - margin) {
			top = Math.max(margin, triggerBox.top - height - gap);
		}
		panel.style.left = `${Math.round(left)}px`;
		panel.style.top = `${Math.round(top)}px`;
	}

	const labels: Record<NotificationKind, string> = {
		assigned: 'Assigned to you',
		due_today: 'Due today',
		overdue: 'Overdue',
		comment: 'New comment',
		mention: 'You were mentioned',
		board_added: 'Added to a board',
		blocking_completed: 'Blocking card completed',
		board_chat: 'New board chat message',
		space_chat: 'New space chat message'
	};

	onMount(() => {
		void load();
		return onUserEvent((event) => {
			if (event.type !== 'notification.created') return;
			const data = event.data as { notification?: Notification; unread?: number } | undefined;
			if (typeof data?.unread === 'number') unread = data.unread;
			if (data?.notification && open) {
				if (!items.some((item) => item.id === data.notification!.id)) {
					items = [data.notification, ...items];
				}
			}
		});
	});

	async function load(): Promise<void> {
		loading = true;
		error = null;
		try {
			const response = await fetch('/api/v1/notifications?limit=30', { credentials: 'include' });
			if (!response.ok) throw new Error(`Notifications failed (${response.status})`);
			const data = (await response.json()) as { items: Notification[]; unread: number };
			items = data.items ?? [];
			unread = data.unread ?? 0;
		} catch (err) {
			error = err instanceof Error ? err.message : 'Notifications unavailable';
		} finally {
			loading = false;
		}
	}

	function handleWindowKeydown(event: KeyboardEvent): void {
		if (event.key === 'Escape' && open) {
			event.preventDefault();
			close();
		}
	}

	function close(restoreFocus = true): void {
		if (!open) return;
		open = false;
		if (restoreFocus) trigger?.focus();
	}

	async function toggle(): Promise<void> {
		if (open) {
			close();
			return;
		}
		open = true;
		await load();
		await tick();
		positionPanel();
		closeButton?.focus();
	}

	$effect(() => {
		if (!open || !panel || !trigger) return;
		positionPanel();
		const frame = requestAnimationFrame(() => positionPanel());
		const reposition = () => positionPanel();
		window.addEventListener('resize', reposition);
		window.addEventListener('scroll', reposition, true);
		const handleOutsideClick = (event: PointerEvent) => {
			const target = event.target;
			if (!(target instanceof Node)) return;
			const path = typeof event.composedPath === 'function' ? event.composedPath() : [];
			if (
				trigger?.contains(target) ||
				panel?.contains(target) ||
				path.includes(trigger as EventTarget) ||
				path.includes(panel as EventTarget)
			) {
				return;
			}
			close(false);
		};
		document.addEventListener('pointerdown', handleOutsideClick, true);
		return () => {
			cancelAnimationFrame(frame);
			window.removeEventListener('resize', reposition);
			window.removeEventListener('scroll', reposition, true);
			document.removeEventListener('pointerdown', handleOutsideClick, true);
		};
	});

	async function markRead(notification: Notification): Promise<void> {
		if (notification.read_at) return;
		await fetch(`/api/v1/notifications/${notification.id}/read`, {
			method: 'POST',
			credentials: 'include'
		}).catch(() => {});
		notification.read_at = new Date().toISOString();
		unread = Math.max(0, unread - 1);
	}

	async function markAll(): Promise<void> {
		await fetch('/api/v1/notifications/read-all', {
			method: 'POST',
			credentials: 'include'
		}).catch(() => {});
		items = items.map((item) => ({ ...item, read_at: item.read_at ?? new Date().toISOString() }));
		unread = 0;
	}

	function subtitle(notification: Notification): string {
		const payload = notification.payload;
		if (typeof payload.card_title === 'string') return payload.card_title;
		if (typeof payload.board_name === 'string') return payload.board_name;
		if (typeof payload.body === 'string') {
			return payload.body.length > 70 ? `${payload.body.slice(0, 70)}…` : payload.body;
		}
		return '';
	}

	function href(notification: Notification): string {
		const payload = notification.payload;
		const spaceId = typeof payload.space_id === 'string' ? payload.space_id : '';
		const boardId = typeof payload.board_id === 'string' ? payload.board_id : '';
		const cardId = typeof payload.card_id === 'string' ? payload.card_id : '';
		if (spaceId) return `/s/${spaceId}`;
		if (boardId && cardId) return `/b/${boardId}/c/${cardId}`;
		if (boardId) return `/b/${boardId}`;
		return '/boards';
	}
</script>

<svelte:window onkeydown={handleWindowKeydown} />

<div class="notifications">
	<button
		type="button"
		class="bell"
		aria-label="Notifications"
		aria-expanded={open}
		bind:this={trigger}
		onclick={toggle}
	>
		<Icon name="bell" size={17} />
		{#if unread > 0}<span class="badge">{unread > 99 ? '99+' : unread}</span>{/if}
	</button>

	{#if open}
		<div
			class="panel"
			role="dialog"
			aria-label="Notifications"
			use:portal
			bind:this={panel}
			style="top:-9999px;left:-9999px"
		>
			<header>
				<h2>Notifications</h2>
				<div class="actions">
					{#if unread > 0}
						<button type="button" class="link" onclick={markAll}>Mark all read</button>
					{/if}
					<button
						type="button"
						class="icon"
						aria-label="Close"
						bind:this={closeButton}
						onclick={() => close()}
					>
						<Icon name="close" size={14} />
					</button>
				</div>
			</header>

			{#if error}<p class="error" role="alert">{error}</p>{/if}
			{#if loading}
				<p class="empty">Loading…</p>
			{:else if items.length === 0}
				<p class="empty">Nothing needs your attention.</p>
			{:else}
				<ul>
					{#each items as notification (notification.id)}
						<li class:unread={!notification.read_at}>
							<a href={href(notification)} onclick={() => markRead(notification)}>
								<span class="kind">{labels[notification.kind] ?? notification.kind}</span>
								{#if subtitle(notification)}<span class="detail">
										{subtitle(notification)}
									</span>{/if}
								<time>{formatRelative(notification.created_at)}</time>
							</a>
						</li>
					{/each}
				</ul>
			{/if}
		</div>
	{/if}
</div>

<style>
	.notifications {
		position: relative;
	}

	.bell {
		position: relative;
		display: inline-grid;
		place-items: center;
		width: 36px;
		height: 36px;
		border: 1px solid transparent;
		border-radius: 8px;
		background: transparent;
		color: inherit;
	}

	.bell:hover {
		background: var(--lacard-hover);
		border-color: var(--lacard-border);
	}

	.badge {
		position: absolute;
		top: 2px;
		right: 1px;
		display: inline-grid;
		place-items: center;
		min-width: 16px;
		height: 16px;
		padding: 0 3px;
		border-radius: 999px;
		background: var(--alert-error-color);
		color: var(--lacard-on-color);
		font-size: 0.56rem;
	}

	.panel {
		position: fixed;
		z-index: 1000;
		top: -9999px;
		left: -9999px;
		width: min(360px, calc(100vw - 16px));
		max-height: min(520px, 72vh);
		overflow-y: auto;
		padding: 12px;
		border: 1px solid var(--lacard-border-strong);
		border-radius: 12px;
		background: var(--container-section-color);
		box-shadow: 0 20px 60px color-mix(in srgb, var(--lacard-shadow-color) 35%, transparent);
	}

	header {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 8px;
		margin-bottom: 8px;
	}

	h2 {
		margin: 0;
		font-size: 0.9rem;
	}

	.actions {
		display: flex;
		align-items: center;
		gap: 6px;
	}

	.link {
		border: 0;
		background: transparent;
		color: inherit;
		font-size: 0.7rem;
		text-decoration: underline;
		opacity: 0.65;
	}

	.icon {
		border: 0;
		background: transparent;
		color: inherit;
	}

	ul {
		display: flex;
		flex-direction: column;
		gap: 2px;
		margin: 0;
		padding: 0;
		list-style: none;
	}

	li a {
		display: flex;
		flex-direction: column;
		gap: 1px;
		padding: 8px;
		border-radius: 8px;
		color: inherit;
		text-decoration: none;
	}

	li a:hover {
		background: var(--lacard-hover);
	}

	li.unread a {
		background: color-mix(in srgb, var(--element-active-color) 8%, transparent);
	}

	.kind {
		font-size: 0.76rem;
		font-weight: 600;
	}

	.detail {
		font-size: 0.72rem;
		opacity: 0.65;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}

	time {
		font-size: 0.64rem;
		opacity: 0.45;
	}

	.empty,
	.error {
		margin: 6px;
		font-size: 0.76rem;
		opacity: 0.55;
		text-align: center;
	}

	.error {
		color: var(--alert-error-color);
	}
</style>
