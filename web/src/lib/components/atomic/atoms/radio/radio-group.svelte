<script lang="ts" module>
	export type RadioOption = {
		value: string;
		label: string;
		disabled?: boolean;
	};
</script>

<script lang="ts">
	import UiRadioGroup from "$lib/components/ui/radio-group/radio-group.svelte";
	import UiLabel from "$lib/components/ui/label/label.svelte";
	import RadioItem from "./radio-item.svelte";
	import { cn } from "$lib/utils.js";

	let {
		options = [],
		value = $bindable(""),
		label,
		orientation = "vertical" as "vertical" | "horizontal",
		error,
		class: className,
	}: {
		options?: RadioOption[];
		value?: string;
		label?: string;
		orientation?: "vertical" | "horizontal";
		error?: string;
		class?: string;
	} = $props();
</script>

<div class={cn("flex flex-col gap-1.5", className)}>
	{#if label}
		<UiLabel>{label}</UiLabel>
	{/if}
	<UiRadioGroup
		bind:value
		class={cn(orientation === "horizontal" && "flex flex-row flex-wrap gap-4")}
	>
		{#each options as option (option.value)}
			<RadioItem value={option.value} label={option.label} disabled={option.disabled} />
		{/each}
	</UiRadioGroup>
	{#if error}
		<p class="text-destructive text-xs">{error}</p>
	{/if}
</div>
