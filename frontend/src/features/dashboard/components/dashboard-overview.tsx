import { IconCircleCheck } from "@tabler/icons-react"
import { type ReactNode, useId } from "react"
import { Card, CardDescription } from "@/components/primitives/card"
import { Icon } from "@/components/primitives/icon"

const counts = [
	{ label: "Projects", detail: null },
	{ label: "Connections", detail: "Private and public" },
	{ label: "Transfers", detail: "Running and paused" },
	{ label: "Runs in the last 24h", detail: "Succeeded, failed and skipped" },
] as const

export function DashboardOverview() {
	return (
		<div className="mx-auto flex max-w-5xl flex-col gap-8 px-4 py-6 sm:px-6 sm:py-10">
			<h1 className="m-0 text-2xl font-semibold text-foreground-strong">Dashboard</h1>
			<dl className="m-0 grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4">
				{counts.map(({ label, detail }) => (
					<Card key={label} className="min-w-0">
						<dt className="w-full truncate text-sm font-medium text-muted-foreground">{label}</dt>
						<dd className="m-0 text-2xl font-semibold text-subtle-foreground tabular-nums">
							<span aria-hidden="true">—</span>
							<span className="sr-only">No data yet</span>
						</dd>
						{detail && <CardDescription className="text-xs">{detail}</CardDescription>}
					</Card>
				))}
			</dl>
			<div className="grid grid-cols-1 gap-4 lg:grid-cols-2">
				<DashboardSection title="Recent Runs">
					<p className="m-0 text-sm text-muted-foreground">No Runs yet.</p>
					<p className="m-0 text-xs text-subtle-foreground">
						Runs appear here once a Transfer runs.
					</p>
				</DashboardSection>
				<DashboardSection title="Failing Transfers">
					<p className="m-0 flex items-center gap-1.5 text-sm text-muted-foreground">
						<Icon icon={IconCircleCheck} className="text-success" />
						No Failing Transfers.
					</p>
				</DashboardSection>
			</div>
		</div>
	)
}

function DashboardSection({ title, children }: { title: string; children: ReactNode }) {
	const titleId = useId()
	return (
		<section aria-labelledby={titleId}>
			<Card className="h-full items-stretch">
				<h2 id={titleId} className="m-0 text-base font-semibold text-foreground-strong">
					{title}
				</h2>
				<div className="flex flex-col items-center gap-1 py-6 text-center">{children}</div>
			</Card>
		</section>
	)
}
