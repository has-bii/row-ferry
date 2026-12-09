import { type QueryClient, QueryClientProvider } from "@tanstack/react-query"
import { ReactQueryDevtools } from "@tanstack/react-query-devtools"
import { MotionConfig } from "motion/react"
import type { ReactNode } from "react"
import { Toaster } from "sonner"

export function AppProvider({
	queryClient,
	children,
}: {
	queryClient: QueryClient
	children: ReactNode
}) {
	return (
		<QueryClientProvider client={queryClient}>
			<MotionConfig reducedMotion="user">
				{children}
				<Toaster theme="dark" position="bottom-right" />
			</MotionConfig>
			<ReactQueryDevtools />
		</QueryClientProvider>
	)
}
