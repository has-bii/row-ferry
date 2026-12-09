import type { QueryClient } from "@tanstack/react-query"
import { createRouter as createTanStackRouter, type RouterHistory } from "@tanstack/react-router"
import { PageError } from "@/components/page-error"
import { routeTree } from "./routeTree.gen"

export type RouterContext = { queryClient: QueryClient }

export function getRouter({
	queryClient,
	history,
	defaultPendingMs,
	defaultPendingMinMs,
}: {
	queryClient: QueryClient
	history?: RouterHistory
	defaultPendingMs?: number
	defaultPendingMinMs?: number
}) {
	return createTanStackRouter({
		routeTree,
		history,
		defaultPendingMs,
		defaultPendingMinMs,
		context: { queryClient },
		scrollRestoration: true,
		defaultPreload: "intent",
		defaultPreloadStaleTime: 0,
		defaultErrorComponent: PageError,
	})
}

declare module "@tanstack/react-router" {
	interface Register {
		router: ReturnType<typeof getRouter>
	}
}
