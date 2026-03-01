<script lang="ts">
	import { LoginForm } from '$lib/components/atomic/organisms';
	import * as Card from '$lib/components/ui/card';

	type Props = {
		onSubmit: (email: string, password: string) => void | Promise<void>;
		loading?: boolean;
		error?: string | null;
	};

	let { onSubmit, loading = false, error = null }: Props = $props();
</script>

<div class="flex min-h-screen items-center justify-center bg-background p-4">
	<Card.Root class="w-full max-w-sm">
		<Card.Header class="text-center">
			<Card.Title class="text-2xl">Sign in</Card.Title>
			<Card.Description>Enter your credentials to access your account</Card.Description>
		</Card.Header>
		<Card.Content>
			<LoginForm {onSubmit} {loading} {error} />
		</Card.Content>
		<Card.Footer class="flex-col gap-2 text-center text-sm">
			<a href="/auth/forgot-password" class="text-muted-foreground hover:underline">
				Forgot your password?
			</a>
			<p class="text-muted-foreground">
				Don't have an account?
				<a href="/auth/register" class="text-foreground hover:underline">Register</a>
			</p>
		</Card.Footer>
	</Card.Root>
</div>
