<script lang="ts">
	import { authApi } from '$lib/graphql';
	import { ForgotPasswordTemplate } from '$lib/components/atomic/templates/auth';

	let loading = $state(false);
	let error = $state<string | null>(null);
	let success = $state(false);

	async function handleSubmit(email: string) {
		loading = true;
		error = null;
		const result = await authApi.forgotPassword(email);
		loading = false;
		if (result.error) {
			error = result.error.message;
		} else {
			success = true;
		}
	}
</script>

<ForgotPasswordTemplate {loading} {error} {success} onSubmit={handleSubmit} />
