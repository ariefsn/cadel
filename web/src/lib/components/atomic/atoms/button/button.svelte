<script lang="ts" module>
	export {
		buttonVariants,
		type ButtonVariant,
		type ButtonSize,
		type ButtonProps,
	} from "$lib/components/ui/button/button.svelte";
</script>

<script lang="ts">
	import UiButton from "$lib/components/ui/button/button.svelte";
	import type { ButtonProps } from "$lib/components/ui/button/button.svelte";
	import LoaderCircleIcon from "@lucide/svelte/icons/loader-circle";
	import { cn } from "$lib/utils.js";

	let {
		loading = false,
		disabled,
		class: className,
		children,
		...restProps
	}: ButtonProps & { loading?: boolean } = $props();
</script>

<UiButton class={cn(className)} disabled={disabled || loading} {...restProps}>
	{#if loading}
		<LoaderCircleIcon class="animate-spin" />
	{/if}
	{@render children?.()}
</UiButton>
