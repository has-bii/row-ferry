import { useMutation, useQueryClient } from "@tanstack/react-query"
import { api } from "@/lib/api-client"
import type { MutationConfig } from "@/lib/query-client"

export const signOut = () => {
	return api<null>({ method: "post", url: "/auth/logout" })
}

type UseSignOutOptions = {
	mutationConfig?: MutationConfig<typeof signOut>
}

export const useSignOut = ({ mutationConfig }: UseSignOutOptions = {}) => {
	const queryClient = useQueryClient()

	const { onSettled, ...restConfig } = mutationConfig || {}

	return useMutation({
		onSettled: (...args) => {
			queryClient.clear()
			onSettled?.(...args)
		},
		...restConfig,
		mutationFn: signOut,
	})
}
