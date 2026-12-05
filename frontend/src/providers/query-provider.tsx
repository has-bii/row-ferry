import { type QueryClient, QueryClientProvider } from "@tanstack/react-query"
import type { ReactNode } from "react"

export function QueryProvider({
	queryClient,
	children,
}: {
	queryClient: QueryClient
	children: ReactNode
}) {
	return <QueryClientProvider client={queryClient}>{children}</QueryClientProvider>
}
