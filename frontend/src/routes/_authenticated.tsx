import { createFileRoute, Outlet, redirect } from "@tanstack/react-router"
import { SidebarInset } from "@/components/primitives/sidebar"
import { meQueryOptions } from "@/features/auth/queries/me.query"
import { AppSidebar } from "@/features/dashboard/components/app-sidebar"
import { isApiError } from "@/lib/api-error"

export const Route = createFileRoute("/_authenticated")({
	beforeLoad: async ({ context }) => {
		try {
			await context.queryClient.fetchQuery(meQueryOptions())
		} catch (error) {
			if (isApiError(error) && error.status === 401) throw redirect({ to: "/sign-in" })
			throw error
		}
	},
	component: AuthenticatedLayout,
})

function AuthenticatedLayout() {
	return (
		<>
			<AppSidebar />
			<SidebarInset>
				<Outlet />
			</SidebarInset>
		</>
	)
}
