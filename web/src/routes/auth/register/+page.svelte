<script lang="ts">
	import { goto } from '$app/navigation';
	import { authApi } from '$lib/graphql';
	import { RegisterTemplate } from '$lib/components/atomic/templates/auth';

	let loading = $state(false);
	let error = $state<string | null>(null);

	async function handleSubmit(
		firstName: string,
		lastName: string,
		email: string,
		password: string
	) {
		loading = true;
		error = null;
		const result = await authApi.register({ firstName, lastName, email, password });
		loading = false;
		if (result.error) {
			error = result.error.message;
		} else {
			goto('/');
		}
	}
</script>

<RegisterTemplate {loading} {error} onSubmit={handleSubmit} />
