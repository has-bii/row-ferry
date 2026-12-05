import { createFileRoute } from "@tanstack/react-router"
import { UnderConstruction } from "@/features/dashboard/components/under-construction"

export const Route = createFileRoute("/_authenticated/connections")({
	component: Connections,
})

function Connections() {
	return (
		<UnderConstruction
			title="Connections"
			description="Manage public Connections every Project can use."
		/>
	)
}
