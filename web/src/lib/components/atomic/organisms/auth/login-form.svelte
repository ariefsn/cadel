<script lang="ts">
	import { FormField, PasswordField } from '$lib/components/atomic/molecules';
	import { Button } from '$lib/components/atomic/atoms';

	type Props = {
		onSubmit: (email: string, password: string) => void | Promise<void>;
		loading?: boolean;
		error?: string | null;
	};

	let { onSubmit, loading = false, error = null }: Props = $props();

	let email = $state('');
	let password = $state('');

	function handleSubmit(e: SubmitEvent) {
		e.preventDefault();
		onSubmit(email, password);
	}
</script>

<form onsubmit={handleSubmit} class="flex flex-col gap-4">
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
	<PasswordField label="Password" autocomplete="current-password" required bind:value={password} />
	<Button type="submit" class="w-full" {loading} disabled={loading}>Sign in</Button>
</form>
