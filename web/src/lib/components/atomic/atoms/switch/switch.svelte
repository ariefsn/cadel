<script lang="ts" module>
	let counter = 0;
</script>

<script lang="ts">
	import UiSwitch from "$lib/components/ui/switch/switch.svelte";
	import UiLabel from "$lib/components/ui/label/label.svelte";
	import { cn } from "$lib/utils.js";

	let {
		label,
		checked = $bindable(false),
		disabled = false,
		error,
		class: className,
		id,
		labelPosition = "right" as "left" | "right",
	}: {
		label?: string;
		checked?: boolean;
		disabled?: boolean;
		error?: string;
		class?: string;
		id?: string;
		labelPosition?: "left" | "right";
	} = $props();

	const switchId = id ?? `atom-switch-${++counter}`;
</script>

<div class={cn("flex flex-col gap-1.5", className)}>
	<div class="flex items-center gap-2">
		{#if label && labelPosition === "left"}
			<UiLabel for={switchId} class={cn(disabled && "cursor-not-allowed opacity-50")}>
				{label}
			</UiLabel>
		{/if}
		<UiSwitch id={switchId} bind:checked {disabled} />
		{#if label && labelPosition === "right"}
			<UiLabel for={switchId} class={cn(disabled && "cursor-not-allowed opacity-50")}>
				{label}
			</UiLabel>
		{/if}
	</div>
	{#if error}
		<p class="text-destructive text-xs">{error}</p>
	{/if}
</div>
