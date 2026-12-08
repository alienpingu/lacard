<script lang="ts">
	import '@oicl/openbridge-webcomponents/dist/components/calendar/calendar.js';
	import type { CalendarEvent } from '@oicl/openbridge-webcomponents/dist/components/calendar/calendar.js';

	let {
		events,
		selectedDate = null,
		date = new Date(),
		locale,
		onDateSelect
	}: {
		events: CalendarEvent[];
		selectedDate?: Date | null;
		date?: Date;
		locale?: string;
		onDateSelect?: (date: Date) => void;
	} = $props();

	type CalendarElement = HTMLElement & {
		events: CalendarEvent[];
		selectedDate: Date | null;
		date: Date;
		locale?: string;
	};

	let element: CalendarElement | undefined = $state();

	$effect(() => {
		if (!element) return;
		element.events = events;
		element.selectedDate = selectedDate;
		element.date = date;
		element.locale = locale;
	});

	$effect(() => {
		if (!element || !onDateSelect) return;
		const handler = (event: Event) => {
			const detail = (event as CustomEvent<{ date: Date }>).detail;
			if (detail?.date) onDateSelect(detail.date);
		};
		element.addEventListener('date-select', handler);
		return () => element?.removeEventListener('date-select', handler);
	});
</script>

<obc-calendar bind:this={element} type="large"></obc-calendar>
