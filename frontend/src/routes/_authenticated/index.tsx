import { createFileRoute } from "@tanstack/react-router"
import { SignOutButton } from "@/features/auth/components/sign-out-button"

export const Route = createFileRoute("/_authenticated/")({
	component: Home,
})

function Home() {
	return (
		<main className="mx-auto max-w-xl px-6 py-16">
			<h1 className="m-0 text-2xl font-semibold text-foreground-strong">RowFerry</h1>
			<p className="mt-3 mb-0 text-base text-muted-foreground">
				Scheduled transfers between PostgreSQL databases.
			</p>
			<div className="mt-8">
				<SignOutButton />
			</div>
		</main>
	)
}
