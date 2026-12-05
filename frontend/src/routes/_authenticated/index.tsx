import { createFileRoute } from "@tanstack/react-router"
import { SignOutButton } from "@/features/auth/components/sign-out-button"

export const Route = createFileRoute("/_authenticated/")({
	component: Home,
})

function Home() {
	return (
		<main className="mx-auto max-w-xl px-6 py-16">
			<h1 className="text-4xl font-bold tracking-tight">RowFerry</h1>
			<p className="mt-3 text-slate-600">Scheduled transfers between PostgreSQL databases.</p>
			<div className="mt-8">
				<SignOutButton />
			</div>
		</main>
	)
}
