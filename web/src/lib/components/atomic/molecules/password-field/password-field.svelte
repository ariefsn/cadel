<script lang="ts">
	import { Input, Button } from '$lib/components/atomic/atoms';
	import EyeIcon from '@lucide/svelte/icons/eye';
	import EyeOffIcon from '@lucide/svelte/icons/eye-off';
	import type { WithElementRef } from '$lib/utils.js';
	import type { HTMLInputAttributes } from 'svelte/elements';

	type Props = WithElementRef<Omit<HTMLInputAttributes, 'type'>> & {
		label?: string;
		error?: string;
		value?: string;
	};

	let { label, error, value = $bindable(''), class: className, ...rest }: Props = $props();

	let show = $state(false);
</script>

<div class="flex flex-col gap-1.5">
	{#if label}
		<span class="text-sm font-medium leading-none">{label}</span>
	{/if}
	<div class="relative">
		<Input
			type={show ? 'text' : 'password'}
			class="pr-10 {className ?? ''}"
			bind:value
			{...rest}
		/>
		<Button
			variant="ghost"
			size="icon"
			type="button"
			class="absolute right-0 top-0 h-9 w-9"
			onclick={() => (show = !show)}
		>
			{#if show}
				<EyeOffIcon class="h-4 w-4" />
			{:else}
				<EyeIcon class="h-4 w-4" />
			{/if}
		</Button>
	</div>
	{#if error}
		<p class="text-destructive text-xs">{error}</p>
	{/if}
</div>
