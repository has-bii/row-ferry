import { createFileRoute, redirect } from "@tanstack/react-router"
import { meQueryOptions } from "@/features/auth/queries/me.query"
import { UsersPage } from "@/features/users/components/users-page"

export const Route = createFileRoute("/_authenticated/users")({
	beforeLoad: async ({ context }) => {
		const user = await context.queryClient.query(meQueryOptions())
		if (user.role !== "admin") throw redirect({ to: "/" })
	},
	component: UsersPage,
})
