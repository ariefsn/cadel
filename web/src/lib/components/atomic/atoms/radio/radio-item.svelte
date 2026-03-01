<script lang="ts">
	import UiRadioGroupItem from "$lib/components/ui/radio-group/radio-group-item.svelte";
	import UiLabel from "$lib/components/ui/label/label.svelte";
	import { cn } from "$lib/utils.js";

	let {
		value,
		label,
		disabled = false,
		class: className,
	}: {
		value: string;
		label?: string;
		disabled?: boolean;
		class?: string;
	} = $props();

	const itemId = `atom-radio-item-${value}`;
</script>

<div class={cn("flex items-center gap-2", className)}>
	<UiRadioGroupItem id={itemId} {value} {disabled} />
	{#if label}
		<UiLabel for={itemId} class={cn(disabled && "cursor-not-allowed opacity-50")}>
			{label}
		</UiLabel>
	{/if}
</div>
