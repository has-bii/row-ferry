import { createFileRoute, useRouter } from "@tanstack/react-router"

export const Route = createFileRoute("/")({
	loader: async ({ abortController }) => {
		const response = await fetch("/api/health", {
			signal: abortController.signal,
		})
		if (!response.ok) throw new Error(`Health check failed: HTTP ${response.status}`)

		const health: unknown = await response.json()
		if (
			typeof health !== "object" ||
			health === null ||
			!("status" in health) ||
			health.status !== "ok"
		) {
			throw new Error("Unexpected health response")
		}
	},
	pendingComponent: () => <Home status="Checking API…" />,
	errorComponent: HealthError,
	component: () => <Home status="API is healthy" />,
})

function HealthError() {
	const router = useRouter()
	return <Home status="API health check failed" retry={() => void router.invalidate()} />
}

function Home({ status, retry }: { status: string; retry?: () => void }) {
	return (
		<main className="mx-auto max-w-xl px-6 py-16">
			<h1 className="text-4xl font-bold tracking-tight">RowFerry</h1>
			<p className="mt-3 text-slate-600">Scheduled transfers between PostgreSQL databases.</p>
			<section
				className="mt-8 rounded-xl border border-slate-200 bg-slate-50 p-5"
				aria-labelledby="api-status"
			>
				<h2 id="api-status" className="text-sm font-semibold text-slate-700">
					Backend status
				</h2>
				<p role="status" className="mt-1 text-lg font-medium text-slate-900">
					{status}
				</p>
				{retry && (
					<button
						type="button"
						className="mt-4 rounded-md bg-slate-900 px-3 py-2 text-sm font-medium text-white hover:bg-slate-700"
						onClick={retry}
					>
						Retry health check
					</button>
				)}
			</section>
		</main>
	)
}
