<script lang="ts">
	import { page } from '$app/state';
	import { goto } from '$app/navigation';
	import { authApi } from '$lib/graphql';
	import { ResetPasswordTemplate } from '$lib/components/atomic/templates/auth';

	const token = $derived(page.url.searchParams.get('token') ?? '');
	const invalidToken = $derived(!token);

	let loading = $state(false);
	let error = $state<string | null>(null);
	let success = $state(false);

	async function handleSubmit(newPassword: string) {
		loading = true;
		error = null;
		const result = await authApi.resetPassword(token, newPassword);
		loading = false;
		if (result.error) {
			error = result.error.message;
		} else {
			success = true;
			setTimeout(() => goto('/auth/login'), 2000);
		}
	}
</script>

<ResetPasswordTemplate {loading} {error} {success} {invalidToken} onSubmit={handleSubmit} />
