<script lang="ts" module>
	import { tv } from "tailwind-variants";

	export const headingVariants = tv({
		base: "font-semibold tracking-tight",
		variants: {
			as: {
				h1: "text-4xl",
				h2: "text-3xl",
				h3: "text-2xl",
				h4: "text-xl",
				h5: "text-lg",
				h6: "text-base",
			},
		},
		defaultVariants: {
			as: "h2",
		},
	});

	export type HeadingTag = "h1" | "h2" | "h3" | "h4" | "h5" | "h6";
</script>

<script lang="ts">
	import { cn } from "$lib/utils.js";
	import type { Snippet } from "svelte";

	let {
		as = "h2" as HeadingTag,
		class: className,
		children,
	}: {
		as?: HeadingTag;
		class?: string;
		children?: Snippet;
	} = $props();
</script>

<svelte:element this={as} class={cn(headingVariants({ as }), className)}>
	{@render children?.()}
</svelte:element>
