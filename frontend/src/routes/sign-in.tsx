import { createFileRoute } from "@tanstack/react-router"

export const Route = createFileRoute("/sign-in")({
	component: SignInPage,
})

function SignInPage() {
	return (
		<main className="mx-auto max-w-sm px-6 py-16">
			<h1 className="text-2xl font-semibold tracking-tight">Sign in to RowFerry</h1>
		</main>
	)
}
