import { createMemoryHistory, RouterProvider } from "@tanstack/react-router"
import { render } from "@testing-library/react"
import { createQueryClient } from "@/lib/query-client"
import { RootProvider } from "@/providers/root-provider"
import { getRouter } from "@/router"

export function renderApp(url: string) {
	const queryClient = createQueryClient()
	const router = getRouter({
		queryClient,
		history: createMemoryHistory({ initialEntries: [url] }),
	})
	render(
		<RootProvider queryClient={queryClient}>
			<RouterProvider router={router} />
		</RootProvider>,
	)
	return { router }
}
