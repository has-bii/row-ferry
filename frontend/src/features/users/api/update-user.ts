import { useMutation, useQueryClient } from "@tanstack/react-query"
import z from "zod"
import { api } from "@/lib/api-client"
import type { MutationConfig } from "@/lib/query-client"
import type { User } from "@/types/api"
import { nameSchema, roleSchema } from "../schema/user.schema"
import { getUsersQueryOptions } from "./get-users"

export const updateUserInputSchema = z.object({
	name: nameSchema,
	role: roleSchema,
})

export type UpdateUserInput = z.infer<typeof updateUserInputSchema>

type UpdateUserArgs = {
	userId: string
	data: UpdateUserInput
}

export const updateUser = ({ userId, data }: UpdateUserArgs) => {
	return api<User>({ method: "patch", url: `/users/${userId}`, data })
}

type UseUpdateUserOptions = {
	mutationConfig?: MutationConfig<typeof updateUser>
}

export const useUpdateUser = ({ mutationConfig }: UseUpdateUserOptions = {}) => {
	const queryClient = useQueryClient()

	const { onSettled, ...restConfig } = mutationConfig || {}

	return useMutation({
		onSettled: (...args) => {
			queryClient.invalidateQueries({ queryKey: getUsersQueryOptions().queryKey })
			onSettled?.(...args)
		},
		...restConfig,
		mutationFn: updateUser,
	})
}
