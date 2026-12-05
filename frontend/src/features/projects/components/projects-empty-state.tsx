import { IconArrowsExchange, IconDatabase, IconPlug, IconPlus } from "@tabler/icons-react"
import type { ReactNode } from "react"
import { cn } from "@/lib/cn"

function Tile({ children, highlighted = false }: { children: ReactNode; highlighted?: boolean }) {
	return (
		<div
			className={cn(
				"flex size-8 items-center justify-center rounded-md border bg-popover",
				highlighted ? "border-primary text-primary" : "border-border text-muted-foreground",
			)}
		>
			{children}
		</div>
	)
}

export function ProjectsEmptyState() {
	return (
		<div className="flex min-h-80 flex-1 items-center justify-center gap-6 self-stretch rounded-lg border border-dashed border-border-strong p-6">
			<div className="grid grid-cols-2 gap-2 rounded-lg border border-border bg-card p-3">
				<Tile>
					<IconDatabase size={16} stroke={2.25} aria-hidden />
				</Tile>
				<Tile>
					<IconArrowsExchange size={16} stroke={2.25} aria-hidden />
				</Tile>
				<Tile>
					<IconPlug size={16} stroke={2.25} aria-hidden />
				</Tile>
				<Tile highlighted>
					<IconPlus size={16} stroke={2.25} aria-hidden />
				</Tile>
			</div>
			<div className="flex flex-col gap-1.5">
				<p className="m-0 text-lg font-medium text-foreground-strong">Create a Project</p>
				<p className="m-0 max-w-90 text-base text-muted-foreground">
					Create your first Project to start adding Transfers.
				</p>
			</div>
		</div>
	)
}
