import { useMutation, useQueryClient } from "@tanstack/react-query"
import { useNavigate } from "@tanstack/react-router"
import { signOut } from "../api/auth.api"

export function useSignOutMutation() {
	const queryClient = useQueryClient()
	const navigate = useNavigate()
	return useMutation({
		mutationFn: signOut,
		onSuccess: async () => {
			queryClient.clear()
			await navigate({ to: "/sign-in" })
		},
	})
}
