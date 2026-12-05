import { createFileRoute } from "@tanstack/react-router"
import { UnderConstruction } from "@/features/dashboard/components/under-construction"

export const Route = createFileRoute("/_authenticated/projects")({
	component: Projects,
})

function Projects() {
	return <UnderConstruction title="Projects" description="Group your Transfers into Projects." />
}
