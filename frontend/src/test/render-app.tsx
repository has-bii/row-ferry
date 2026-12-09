import { createMemoryHistory, RouterProvider } from "@tanstack/react-router"
import { render } from "@testing-library/react"
import { createQueryClient } from "@/lib/query-client"
import { AppProvider } from "@/providers/app-provider"
import { getRouter } from "@/router"

export function renderApp(url: string) {
	const queryClient = createQueryClient()
	const router = getRouter({
		queryClient,
		history: createMemoryHistory({ initialEntries: [url] }),
		defaultPendingMs: 0,
		defaultPendingMinMs: 0,
	})
	render(
		<AppProvider queryClient={queryClient}>
			<RouterProvider router={router} />
		</AppProvider>,
	)
	return { router }
}
