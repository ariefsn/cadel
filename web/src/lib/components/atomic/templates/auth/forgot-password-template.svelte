<script lang="ts">
	import { ForgotPasswordForm } from '$lib/components/atomic/organisms';
	import * as Card from '$lib/components/ui/card';

	type Props = {
		onSubmit: (email: string) => void | Promise<void>;
		loading?: boolean;
		error?: string | null;
		success?: boolean;
	};

	let { onSubmit, loading = false, error = null, success = false }: Props = $props();
</script>

<div class="flex min-h-screen items-center justify-center bg-background p-4">
	<Card.Root class="w-full max-w-sm">
		<Card.Header class="text-center">
			<Card.Title class="text-2xl">Forgot password</Card.Title>
			<Card.Description>
				Enter your email and we'll send you a reset link
			</Card.Description>
		</Card.Header>
		<Card.Content>
			<ForgotPasswordForm {onSubmit} {loading} {error} {success} />
		</Card.Content>
		<Card.Footer class="justify-center text-sm">
			<a href="/auth/login" class="text-muted-foreground hover:underline">Back to sign in</a>
		</Card.Footer>
	</Card.Root>
</div>
