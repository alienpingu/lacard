<script lang="ts">
	import { avatarColor, initials } from '$lib/utils/avatar';

	let {
		name,
		size = 28,
		title = ''
	}: {
		name: string;
		size?: number;
		title?: string;
	} = $props();
</script>

<span
	class="avatar"
	style={`--size:${size}px; --avatar:${avatarColor(name || '?')}`}
	title={title || name}
	aria-hidden={title ? undefined : 'true'}
>
	{initials(name)}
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
		color: #fff;
		font-size: calc(var(--size) * 0.38);
		font-weight: 600;
		letter-spacing: 0.02em;
		flex: none;
		user-select: none;
	}
</style>
