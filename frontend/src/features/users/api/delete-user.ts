import { useMutation, useQueryClient } from "@tanstack/react-query"
import { api } from "@/lib/api-client"
import type { MutationConfig } from "@/lib/query-client"
import { getUsersQueryOptions } from "./get-users"

type DeleteUserArgs = {
	userId: string
}

export const deleteUser = ({ userId }: DeleteUserArgs) => {
	return api<null>({ method: "delete", url: `/users/${userId}` })
}

type UseDeleteUserOptions = {
	mutationConfig?: MutationConfig<typeof deleteUser>
}

export const useDeleteUser = ({ mutationConfig }: UseDeleteUserOptions = {}) => {
	const queryClient = useQueryClient()

	const { onSettled, ...restConfig } = mutationConfig || {}

	return useMutation({
		onSettled: (...args) => {
			queryClient.invalidateQueries({ queryKey: getUsersQueryOptions().queryKey })
			onSettled?.(...args)
		},
		...restConfig,
		mutationFn: deleteUser,
	})
}
