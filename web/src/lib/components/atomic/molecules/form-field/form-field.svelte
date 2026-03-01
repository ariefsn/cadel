<script lang="ts">
	import { Input } from '$lib/components/atomic/atoms';
	import type { WithElementRef } from '$lib/utils.js';
	import type { HTMLInputAttributes } from 'svelte/elements';

	type Props = WithElementRef<Omit<HTMLInputAttributes, 'type'> & { type?: string }> & {
		label?: string;
		error?: string;
	};

	let { value = $bindable(), ...props }: Props = $props();
</script>

<Input bind:value {...props} />
