<script lang="ts">
	import { RegisterForm } from '$lib/components/atomic/organisms';
	import * as Card from '$lib/components/ui/card';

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
</script>

<div class="flex min-h-screen items-center justify-center bg-background p-4">
	<Card.Root class="w-full max-w-sm">
		<Card.Header class="text-center">
			<Card.Title class="text-2xl">Create account</Card.Title>
			<Card.Description>Fill in the details below to get started</Card.Description>
		</Card.Header>
		<Card.Content>
			<RegisterForm {onSubmit} {loading} {error} />
		</Card.Content>
		<Card.Footer class="justify-center text-sm">
			<p class="text-muted-foreground">
				Already have an account?
				<a href="/auth/login" class="text-foreground hover:underline">Sign in</a>
			</p>
		</Card.Footer>
	</Card.Root>
</div>
