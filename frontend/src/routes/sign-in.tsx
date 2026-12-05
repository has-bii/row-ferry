import { createFileRoute, redirect } from "@tanstack/react-router"
import { Card } from "@/components/primitives/card"
import { SignInForm } from "@/features/auth/components/sign-in-form"
import { meQueryOptions } from "@/features/auth/queries/me.query"
import { isApiError } from "@/lib/api-error"

export const Route = createFileRoute("/sign-in")({
	beforeLoad: async ({ context }) => {
		try {
			await context.queryClient.fetchQuery(meQueryOptions())
		} catch (error) {
			if (isApiError(error) && error.status === 401) return
			throw error
		}
		throw redirect({ to: "/" })
	},
	component: SignInPage,
})

function SignInPage() {
	return (
		<main className="flex min-h-screen flex-col items-center justify-center gap-6 bg-background px-6">
			<p className="m-0 text-2xl font-semibold text-foreground-strong">RowFerry</p>
			<Card className="w-full max-w-90 items-stretch gap-4 p-6">
				<h1 className="m-0 text-xl font-semibold text-foreground-strong">Sign in</h1>
				<SignInForm />
			</Card>
		</main>
	)
}
