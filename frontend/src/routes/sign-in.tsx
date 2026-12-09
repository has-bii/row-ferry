import { createFileRoute, redirect } from "@tanstack/react-router"
import { Logo } from "@/components/logo"
import { Card } from "@/components/primitives/card"
import { getMeQueryOptions } from "@/features/auth/api/get-me"
import { SignInForm } from "@/features/auth/components/sign-in-form"
import { isApiError } from "@/lib/api-error"

export const Route = createFileRoute("/sign-in")({
	beforeLoad: async ({ context }) => {
		try {
			await context.queryClient.query(getMeQueryOptions())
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
			<Logo />
			<Card className="w-full max-w-90 items-stretch gap-4 p-6">
				<h1 className="m-0 text-xl font-semibold text-foreground-strong">Sign in</h1>
				<SignInForm />
			</Card>
		</main>
	)
}
