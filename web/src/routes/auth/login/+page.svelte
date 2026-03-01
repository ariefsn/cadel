<script lang="ts">
	import { goto } from '$app/navigation';
	import { LoginTemplate } from '$lib/components/atomic/templates/auth';
	import { authApi } from '$lib/graphql';

	let loading = $state(false);
	let error = $state<string | null>(null);

	async function handleSubmit(email: string, password: string) {
		loading = true;
		error = null;
		console.log('handleSubmit', email, password);
		const result = await authApi.login({ email, password });
		loading = false;
		if (result.error) {
			error = result.error.message;
		} else {
			goto('/');
		}
	}
</script>

<LoginTemplate {loading} {error} onSubmit={handleSubmit} />
