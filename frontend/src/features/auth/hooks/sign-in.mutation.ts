import { useMutation, useQueryClient } from "@tanstack/react-query"
import { useNavigate } from "@tanstack/react-router"
import { signIn } from "../api/auth.api"
import { meQueryOptions } from "../queries/me.query"

export function useSignInMutation() {
	const queryClient = useQueryClient()
	const navigate = useNavigate()
	return useMutation({
		mutationFn: signIn,
		onSuccess: async (user) => {
			queryClient.setQueryData(meQueryOptions().queryKey, user)
			await navigate({ to: "/" })
		},
	})
}
