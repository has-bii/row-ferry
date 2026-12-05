import { createFileRoute } from "@tanstack/react-router"
import { UnderConstruction } from "@/features/dashboard/components/under-construction"

export const Route = createFileRoute("/_authenticated/account")({
	component: Account,
})

function Account() {
	return <UnderConstruction title="Account" description="Change your password." />
}
