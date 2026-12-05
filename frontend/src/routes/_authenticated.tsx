import { createFileRoute, Outlet, redirect } from "@tanstack/react-router"
import { meQueryOptions } from "@/features/auth/queries/me.query"
import { isApiError } from "@/lib/api-error"

export const Route = createFileRoute("/_authenticated")({
	beforeLoad: async ({ context }) => {
		try {
			await context.queryClient.ensureQueryData(meQueryOptions())
		} catch (error) {
			if (isApiError(error) && error.status === 401) throw redirect({ to: "/sign-in" })
			throw error
		}
	},
	component: Outlet,
})
