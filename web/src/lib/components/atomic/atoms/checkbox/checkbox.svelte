<script lang="ts" module>
	let counter = 0;
</script>

<script lang="ts">
	import UiCheckbox from "$lib/components/ui/checkbox/checkbox.svelte";
	import UiLabel from "$lib/components/ui/label/label.svelte";
	import { cn } from "$lib/utils.js";

	let {
		label,
		checked = $bindable(false),
		indeterminate = $bindable(false),
		disabled = false,
		error,
		class: className,
		id,
	}: {
		label?: string;
		checked?: boolean;
		indeterminate?: boolean;
		disabled?: boolean;
		error?: string;
		class?: string;
		id?: string;
	} = $props();

	const checkboxId = id ?? `atom-checkbox-${++counter}`;
</script>

<div class={cn("flex flex-col gap-1.5", className)}>
	<div class="flex items-center gap-2">
		<UiCheckbox
			id={checkboxId}
			bind:checked
			bind:indeterminate
			{disabled}
			aria-invalid={error ? true : undefined}
		/>
		{#if label}
			<UiLabel for={checkboxId} class={cn(disabled && "cursor-not-allowed opacity-50")}>
				{label}
			</UiLabel>
		{/if}
	</div>
	{#if error}
		<p class="text-destructive text-xs">{error}</p>
	{/if}
</div>
