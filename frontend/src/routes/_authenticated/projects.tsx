import { IconPlus } from "@tabler/icons-react"
import { createFileRoute } from "@tanstack/react-router"
import { Button } from "@/components/primitives/button"
import { ProjectsEmptyState } from "@/features/projects/components/projects-empty-state"

export const Route = createFileRoute("/_authenticated/projects")({
	component: Projects,
})

function Projects() {
	return (
		<div className="mx-auto flex min-h-svh max-w-5xl flex-col gap-6 px-6 py-10">
			<div className="flex items-center justify-between gap-3">
				<div className="flex flex-col gap-1">
					<h1 className="m-0 text-2xl font-semibold text-foreground-strong">Projects</h1>
					<p className="m-0 text-base text-muted-foreground">
						A Project groups the Transfers that move records between your Connections on a schedule.
					</p>
				</div>
				<Button>
					<IconPlus size={16} stroke={2.25} aria-hidden />
					New
				</Button>
			</div>
			<p className="m-0 text-sm text-muted-foreground">0 Projects</p>
			<ProjectsEmptyState />
		</div>
	)
}
