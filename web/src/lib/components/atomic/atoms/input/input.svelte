<script lang="ts" module>
	let counter = 0;
</script>

<script lang="ts">
	import UiInput from "$lib/components/ui/input/input.svelte";
	import UiLabel from "$lib/components/ui/label/label.svelte";
	import { cn } from "$lib/utils.js";
	import type { HTMLInputAttributes } from "svelte/elements";
	import type { WithElementRef } from "$lib/utils.js";

	type Props = WithElementRef<Omit<HTMLInputAttributes, "type"> & { type?: string }> & {
		label?: string;
		error?: string;
	};

	let {
		label,
		error,
		id,
		class: className,
		value = $bindable(),
		...restProps
	}: Props = $props();

	const inputId = id ?? `atom-input-${++counter}`;
</script>

<div class="flex flex-col gap-1.5">
	{#if label}
		<UiLabel for={inputId}>{label}</UiLabel>
	{/if}
	<UiInput
		id={inputId}
		class={cn(className)}
		aria-invalid={error ? true : undefined}
		bind:value
		{...restProps}
	/>
	{#if error}
		<p class="text-destructive text-xs">{error}</p>
	{/if}
</div>
