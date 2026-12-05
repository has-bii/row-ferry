import { useMutation, useQueryClient } from "@tanstack/react-query"
import { createUser } from "../api/users.api"
import { usersQueryOptions } from "../queries/users.query"

export function useCreateUserMutation() {
	const queryClient = useQueryClient()
	return useMutation({
		mutationFn: createUser,
		onSettled: () => queryClient.invalidateQueries({ queryKey: usersQueryOptions().queryKey }),
	})
}
