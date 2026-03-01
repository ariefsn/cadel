<script lang="ts" module>
	import { tv } from "tailwind-variants";

	export const textVariants = tv({
		base: "leading-normal",
		variants: {
			size: {
				xs: "text-xs",
				sm: "text-sm",
				base: "text-base",
				lg: "text-lg",
			},
			weight: {
				normal: "font-normal",
				medium: "font-medium",
				semibold: "font-semibold",
				bold: "font-bold",
			},
			muted: {
				true: "text-muted-foreground",
			},
		},
		defaultVariants: {
			size: "base",
			weight: "normal",
		},
	});

	export type TextTag = "p" | "span" | "div" | "small" | "strong" | "em";
	export type TextSize = "xs" | "sm" | "base" | "lg";
	export type TextWeight = "normal" | "medium" | "semibold" | "bold";
</script>

<script lang="ts">
	import { cn } from "$lib/utils.js";
	import type { Snippet } from "svelte";

	let {
		as = "p" as TextTag,
		size,
		weight,
		muted,
		class: className,
		children,
	}: {
		as?: TextTag;
		size?: TextSize;
		weight?: TextWeight;
		muted?: boolean;
		class?: string;
		children?: Snippet;
	} = $props();
</script>

<svelte:element this={as} class={cn(textVariants({ size, weight, muted }), className)}>
	{@render children?.()}
</svelte:element>
