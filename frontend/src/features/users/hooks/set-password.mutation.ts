import { useMutation, useQueryClient } from "@tanstack/react-query"
import { type SetPasswordRequest, setUserPassword } from "../api/users.api"
import { usersQueryOptions } from "../queries/users.query"

export function useSetPasswordMutation(id: string) {
	const queryClient = useQueryClient()
	return useMutation({
		mutationFn: (body: SetPasswordRequest) => setUserPassword(id, body),
		onSettled: () => queryClient.invalidateQueries({ queryKey: usersQueryOptions().queryKey }),
	})
}
