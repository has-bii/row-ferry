import { useMutation, useQueryClient } from "@tanstack/react-query"
import { type SetUserPasswordRequest, setUserPassword } from "../api/users.api"
import { usersQueryOptions } from "../queries/users.query"

export function useSetPasswordMutation(id: string) {
	const queryClient = useQueryClient()
	return useMutation({
		mutationFn: (body: SetUserPasswordRequest) => setUserPassword(id, body),
		onSettled: () => queryClient.invalidateQueries({ queryKey: usersQueryOptions().queryKey }),
	})
}
