import { createFileRoute, redirect } from "@tanstack/react-router"
import { meQueryOptions } from "@/features/auth/queries/me.query"
import { UnderConstruction } from "@/features/dashboard/components/under-construction"

export const Route = createFileRoute("/_authenticated/users")({
	beforeLoad: async ({ context }) => {
		const user = await context.queryClient.fetchQuery(meQueryOptions())
		if (user.role !== "admin") throw redirect({ to: "/" })
	},
	component: Users,
})

function Users() {
	return (
		<UnderConstruction
			title="Users"
			description="Create Users, change their Role, and reset passwords."
		/>
	)
}
