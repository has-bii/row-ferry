import { useMutation, useQueryClient } from "@tanstack/react-query"
import { type UpdateUserRequest, updateUser } from "../api/users.api"
import { usersQueryOptions } from "../queries/users.query"

export function useUpdateUserMutation(id: string) {
	const queryClient = useQueryClient()
	return useMutation({
		mutationFn: (body: UpdateUserRequest) => updateUser(id, body),
		onSettled: () => queryClient.invalidateQueries({ queryKey: usersQueryOptions().queryKey }),
	})
}
