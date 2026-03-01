<script lang="ts">
	import { FormField, PasswordField } from '$lib/components/atomic/molecules';
	import { Button } from '$lib/components/atomic/atoms';

	type Props = {
		onSubmit: (
			firstName: string,
			lastName: string,
			email: string,
			password: string
		) => void | Promise<void>;
		loading?: boolean;
		error?: string | null;
	};

	let { onSubmit, loading = false, error = null }: Props = $props();

	let firstName = $state('');
	let lastName = $state('');
	let email = $state('');
	let password = $state('');

	function handleSubmit(e: SubmitEvent) {
		e.preventDefault();
		onSubmit(firstName, lastName, email, password);
	}
</script>

<form onsubmit={handleSubmit} class="flex flex-col gap-4">
	{#if error}
		<p class="text-destructive text-sm">{error}</p>
	{/if}
	<div class="grid grid-cols-2 gap-4">
		<FormField label="First name" placeholder="John" autocomplete="given-name" required bind:value={firstName} />
		<FormField label="Last name" placeholder="Doe" autocomplete="family-name" required bind:value={lastName} />
	</div>
	<FormField
		type="email"
		label="Email"
		placeholder="you@example.com"
		autocomplete="email"
		required
		bind:value={email}
	/>
	<PasswordField label="Password" autocomplete="new-password" required bind:value={password} />
	<Button type="submit" class="w-full" {loading} disabled={loading}>Create account</Button>
</form>
