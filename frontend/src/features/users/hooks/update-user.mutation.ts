import { useMutation, useQueryClient } from "@tanstack/react-query"
import { updateUser } from "../api/users.api"
import { usersQueryOptions } from "../queries/users.query"

export function useUpdateUserMutation() {
	const queryClient = useQueryClient()
	return useMutation({
		mutationFn: updateUser,
		onSettled: () => queryClient.invalidateQueries({ queryKey: usersQueryOptions().queryKey }),
	})
}
