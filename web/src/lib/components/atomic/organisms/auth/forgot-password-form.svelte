<script lang="ts">
	import { FormField } from '$lib/components/atomic/molecules';
	import { Button } from '$lib/components/atomic/atoms';

	type Props = {
		onSubmit: (email: string) => void | Promise<void>;
		loading?: boolean;
		error?: string | null;
		success?: boolean;
	};

	let { onSubmit, loading = false, error = null, success = false }: Props = $props();

	let email = $state('');

	function handleSubmit(e: SubmitEvent) {
		e.preventDefault();
		onSubmit(email);
	}
</script>

<form onsubmit={handleSubmit} class="flex flex-col gap-4">
	{#if success}
		<p class="text-sm text-green-600">
			Check your email for a password reset link.
		</p>
	{/if}
	{#if error}
		<p class="text-destructive text-sm">{error}</p>
	{/if}
	<FormField
		type="email"
		label="Email"
		placeholder="you@example.com"
		autocomplete="email"
		required
		bind:value={email}
	/>
	<Button type="submit" class="w-full" {loading} disabled={loading || success}>
		Send reset link
	</Button>
</form>
