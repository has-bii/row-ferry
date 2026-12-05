import type { QueryClient } from "@tanstack/react-query"
import type { ReactNode } from "react"
import { QueryProvider } from "./query-provider"

export function RootProvider({
	queryClient,
	children,
}: {
	queryClient: QueryClient
	children: ReactNode
}) {
	return <QueryProvider queryClient={queryClient}>{children}</QueryProvider>
}
