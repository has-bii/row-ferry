import { Card, CardDescription } from "@/components/primitives/card"

const counts = [
	{ label: "Projects", detail: null },
	{ label: "Connections", detail: "Private and public" },
	{ label: "Transfers", detail: "Running and paused" },
	{ label: "Runs in the last 24h", detail: "Succeeded, failed and skipped" },
] as const

export function DashboardOverview() {
	return (
		<div className="mx-auto flex max-w-5xl flex-col gap-8 px-6 py-10">
			<h1 className="m-0 text-2xl font-semibold text-foreground-strong">Dashboard</h1>
			<section aria-label="Counts" className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4">
				{counts.map(({ label, detail }) => (
					<Card key={label}>
						<h2 className="m-0 text-sm font-medium text-muted-foreground">{label}</h2>
						<p className="m-0 text-2xl font-semibold text-foreground-strong tabular-nums">—</p>
						{detail && <CardDescription className="text-xs">{detail}</CardDescription>}
					</Card>
				))}
			</section>
			<div className="grid grid-cols-1 gap-4 lg:grid-cols-2">
				<DashboardSection title="Recent Runs" emptyText="No Runs yet." />
				<DashboardSection title="Failing Transfers" emptyText="No Failing Transfers." />
			</div>
		</div>
	)
}

function DashboardSection({ title, emptyText }: { title: string; emptyText: string }) {
	return (
		<Card className="items-stretch">
			<h2 className="m-0 text-base font-semibold text-foreground-strong">{title}</h2>
			<p className="m-0 py-6 text-center text-sm text-muted-foreground">{emptyText}</p>
		</Card>
	)
}
