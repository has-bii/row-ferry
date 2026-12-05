import { type QueryClient, QueryClientProvider } from "@tanstack/react-query"
import { MotionConfig } from "motion/react"
import type { ReactNode } from "react"

export function AppProvider({
	queryClient,
	children,
}: {
	queryClient: QueryClient
	children: ReactNode
}) {
	return (
		<QueryClientProvider client={queryClient}>
			<MotionConfig reducedMotion="user">{children}</MotionConfig>
		</QueryClientProvider>
	)
}
