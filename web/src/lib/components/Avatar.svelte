<script lang="ts">
	import { avatarColor, initials } from '$lib/utils/avatar';

	let {
		name,
		size = 28,
		title = '',
		imageUrl = ''
	}: {
		name: string;
		size?: number;
		title?: string;
		imageUrl?: string;
	} = $props();

	let failed = $state(false);

	$effect(() => {
		void imageUrl;
		failed = false;
	});
</script>

<span
	class="avatar"
	style={`--size:${size}px; --avatar:${avatarColor(name || '?')}`}
	title={title || name}
	aria-hidden={title ? undefined : 'true'}
>
	{#if imageUrl && !failed}
		<img
			class="avatar-image"
			src={imageUrl}
			alt=""
			loading="lazy"
			referrerpolicy="no-referrer"
			onerror={() => (failed = true)}
		/>
	{:else}
		{initials(name)}
	{/if}
</span>

<style>
	.avatar {
		display: inline-flex;
		align-items: center;
		justify-content: center;
		width: var(--size);
		height: var(--size);
		border-radius: 50%;
		background: var(--avatar);
		color: var(--lacard-on-color);
		font-size: calc(var(--size) * 0.38);
		font-weight: 600;
		letter-spacing: 0.02em;
		flex: none;
		user-select: none;
		overflow: hidden;
	}

	.avatar-image {
		width: 100%;
		height: 100%;
		object-fit: cover;
		display: block;
	}
</style>
