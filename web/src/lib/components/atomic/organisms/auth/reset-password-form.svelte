<script lang="ts">
	import { PasswordField } from '$lib/components/atomic/molecules';
	import { Button } from '$lib/components/atomic/atoms';

	type Props = {
		onSubmit: (newPassword: string) => void | Promise<void>;
		loading?: boolean;
		error?: string | null;
		success?: boolean;
	};

	let { onSubmit, loading = false, error = null, success = false }: Props = $props();

	let newPassword = $state('');
	let confirmPassword = $state('');
	let confirmError = $state<string | null>(null);

	function handleSubmit(e: SubmitEvent) {
		e.preventDefault();
		if (newPassword !== confirmPassword) {
			confirmError = 'Passwords do not match.';
			return;
		}
		confirmError = null;
		onSubmit(newPassword);
	}
</script>

<form onsubmit={handleSubmit} class="flex flex-col gap-4">
	{#if success}
		<p class="text-sm text-green-600">Password reset successfully. You can now sign in.</p>
	{/if}
	{#if error}
		<p class="text-destructive text-sm">{error}</p>
	{/if}
	<PasswordField label="New password" autocomplete="new-password" required bind:value={newPassword} />
	<PasswordField
		label="Confirm password"
		autocomplete="new-password"
		required
		bind:value={confirmPassword}
		error={confirmError ?? undefined}
	/>
	<Button type="submit" class="w-full" {loading} disabled={loading || success}>
		Reset password
	</Button>
</form>
