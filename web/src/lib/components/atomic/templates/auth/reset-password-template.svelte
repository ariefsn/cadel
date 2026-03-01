<script lang="ts">
	import { ResetPasswordForm } from '$lib/components/atomic/organisms';
	import * as Card from '$lib/components/ui/card';

	type Props = {
		onSubmit: (newPassword: string) => void | Promise<void>;
		loading?: boolean;
		error?: string | null;
		success?: boolean;
		invalidToken?: boolean;
	};

	let {
		onSubmit,
		loading = false,
		error = null,
		success = false,
		invalidToken = false
	}: Props = $props();
</script>

<div class="flex min-h-screen items-center justify-center bg-background p-4">
	<Card.Root class="w-full max-w-sm">
		<Card.Header class="text-center">
			<Card.Title class="text-2xl">Reset password</Card.Title>
			<Card.Description>Enter your new password below</Card.Description>
		</Card.Header>
		<Card.Content>
			{#if invalidToken}
				<p class="text-destructive text-sm text-center">
					This reset link is invalid or has expired.
					<a href="/auth/forgot-password" class="underline">Request a new one</a>.
				</p>
			{:else}
				<ResetPasswordForm {onSubmit} {loading} {error} {success} />
			{/if}
		</Card.Content>
		{#if success}
			<Card.Footer class="justify-center text-sm">
				<a href="/auth/login" class="text-foreground hover:underline">Go to sign in</a>
			</Card.Footer>
		{/if}
	</Card.Root>
</div>
