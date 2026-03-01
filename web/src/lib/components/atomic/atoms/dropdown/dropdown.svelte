<script lang="ts" module>
	let counter = 0;

	export type DropdownOption = {
		value: string;
		label: string;
	};
</script>

<script lang="ts">
	import UiLabel from '$lib/components/ui/label/label.svelte';
	import {
		Select,
		SelectContent,
		SelectItem,
		SelectTrigger
	} from '$lib/components/ui/select/index.js';
	import { cn } from '$lib/utils.js';

	let {
		options = [],
		value = $bindable(''),
		label,
		placeholder = 'Select an option',
		error,
		disabled = false,
		class: className,
		triggerClass,
		id
	}: {
		options?: DropdownOption[];
		value?: string;
		label?: string;
		placeholder?: string;
		error?: string;
		disabled?: boolean;
		class?: string;
		triggerClass?: string;
		id?: string;
	} = $props();

	const dropdownId = id ?? `atom-dropdown-${++counter}`;

	const selected = $derived(options.find((o) => o.value === value));
</script>

<div class={cn('flex flex-col gap-1.5', className)}>
	{#if label}
		<UiLabel for={dropdownId}>{label}</UiLabel>
	{/if}
	<Select type="single" bind:value>
		<SelectTrigger
			id={dropdownId}
			class={cn('w-full', triggerClass)}
			{disabled}
			aria-invalid={error ? true : undefined}
		>
			<span class={cn(!selected && 'text-muted-foreground')}>
				{selected?.label ?? placeholder}
			</span>
		</SelectTrigger>
		<SelectContent>
			{#each options as option (option.value)}
				<SelectItem value={option.value} label={option.label} />
			{/each}
		</SelectContent>
	</Select>
	{#if error}
		<p class="text-xs text-destructive">{error}</p>
	{/if}
</div>
