import { createFileRoute } from "@tanstack/react-router"

export const Route = createFileRoute("/_authenticated/projects")({
	component: Projects,
})

function Projects() {
	return (
		<div className="mx-auto max-w-5xl px-6 py-10">
			<h1 className="m-0 text-2xl font-semibold text-foreground-strong">Projects</h1>
		</div>
	)
}
