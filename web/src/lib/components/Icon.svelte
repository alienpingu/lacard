<script lang="ts">
	let {
		name,
		size = 18,
		label = ''
	}: {
		name: string;
		size?: number;
		label?: string;
	} = $props();

	const paths: Record<string, string> = {
		plus: 'M12 5v14M5 12h14',
		search: 'M11 19a8 8 0 1 0 0-16 8 8 0 0 0 0 16Zm10 2-4.35-4.35',
		menu: 'M4 7h16M4 12h16M4 17h16',
		close: 'M6 6l12 12M18 6L6 18',
		check: 'M5 13l4 4L19 7',
		calendar: 'M4 6h16v14H4V6Zm4-3v4m8-4v4M4 10h16',
		trash: 'M4 7h16M9 7V4h6v3m-8 0 1 13h8l1-13M10 11v6m4-6v6',
		logout: 'M15 4h4v16h-4M10 8l-4 4 4 4M6 12h10',
		settings:
			'M12 15a3 3 0 1 0 0-6 3 3 0 0 0 0 6Zm8-3a8 8 0 0 0-.2-1.7l2-1.5-2-3.4-2.3 1a8 8 0 0 0-2.9-1.7L14.2 2h-4.4l-.4 2.6A8 8 0 0 0 6.5 6.3l-2.3-1-2 3.4 2 1.5A8 8 0 0 0 4 12c0 .6.1 1.2.2 1.7l-2 1.5 2 3.4 2.3-1a8 8 0 0 0 2.9 1.7l.4 2.6h4.4l.4-2.6a8 8 0 0 0 2.9-1.7l2.3 1 2-3.4-2-1.5c.1-.5.2-1.1.2-1.7Z',
		board: 'M4 4h16v16H4V4Zm0 5h16M10 9v11',
		user: 'M12 12a4 4 0 1 0 0-8 4 4 0 0 0 0 8Zm-8 9a8 8 0 0 1 16 0',
		tag: 'M3 12V4h8l9 9-8 8-9-9Zm5-4h.01',
		chevron: 'M7 10l5 5 5-5',
		chevronLeft: 'M15 6l-6 6 6 6',
		chevronRight: 'M9 6l6 6-6 6',
		more: 'M5 12h.01M12 12h.01M19 12h.01',
		drag: 'M9 5h.01M9 12h.01M9 19h.01M15 5h.01M15 12h.01M15 19h.01',
		arrowLeft: 'M19 12H5m6-6-6 6 6 6',
		comment: 'M4 5h16v12H8l-4 4V5Zm4 4h8m-8 4h5',
		chart: 'M4 20V9m5 11V4m5 16v-7m5 7V7',
		send: 'M22 2 11 13M22 2l-7 20-4-9-9-4 20-7Z',
		edit: 'M4 20h4L20 8l-4-4L4 16v4Zm10-14 4 4',
		alert: 'M12 3 2 21h20L12 3Zm0 6v6m0 3h.01',
		clock: 'M12 21a9 9 0 1 0 0-18 9 9 0 0 0 0 18Zm0-13v5l3 2',
		lock: 'M6 10V7a6 6 0 0 1 12 0v3M5 10h14v10H5V10Z',
		copy: 'M9 9h10v10H9V9Zm-4 6H3V3h12v2',
		share: 'M4 12v8h16v-8M12 16V4m0 0-4 4m4-4 4 4',
		list: 'M8 6h13M8 12h13M8 18h13M3 6h.01M3 12h.01M3 18h.01',
		play: 'M8 5v14l11-7-11-7Z',
		pause: 'M8 5v14M16 5v14',
		bell: 'M18 8a6 6 0 1 0-12 0c0 7-3 9-3 9h18s-3-2-3-9M10 21h4'
	};
</script>

<svg
	width={size}
	height={size}
	viewBox="0 0 24 24"
	fill="none"
	stroke="currentColor"
	stroke-width="1.7"
	stroke-linecap="round"
	stroke-linejoin="round"
	aria-hidden={label ? undefined : 'true'}
	role={label ? 'img' : undefined}
	focusable="false"
>
	{#if label}<title>{label}</title>{/if}
	<path d={paths[name] ?? paths.board} />
</svg>
