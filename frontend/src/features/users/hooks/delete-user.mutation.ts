import { useMutation, useQueryClient } from "@tanstack/react-query"
import { deleteUser } from "../api/users.api"
import { usersQueryOptions } from "../queries/users.query"

export function useDeleteUserMutation() {
	const queryClient = useQueryClient()
	return useMutation({
		mutationFn: deleteUser,
		onSettled: () => queryClient.invalidateQueries({ queryKey: usersQueryOptions().queryKey }),
	})
}
