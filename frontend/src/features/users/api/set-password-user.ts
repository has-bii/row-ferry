import { useMutation, useQueryClient } from "@tanstack/react-query"
import z from "zod"
import {
	confirmPasswordSchema,
	passwordSchema,
	passwordsMatch,
} from "@/features/users/schema/user.schema"
import { apiPatch } from "@/lib/api-client"
import type { MutationConfig } from "@/lib/query-client"
import { getUsersQueryOptions } from "./get-users"

export const setPasswordUserInputSchema = z
	.object({
		password: passwordSchema,
		confirmPassword: confirmPasswordSchema,
	})
	.superRefine(passwordsMatch)

export type SetPasswordUserInput = z.infer<typeof setPasswordUserInputSchema>

type SetPasswordUserArgs = {
	userId: string
	data: SetPasswordUserInput
}

export const setPasswordUser = ({
	userId,
	data: { confirmPassword, ...data },
}: SetPasswordUserArgs) => {
	return apiPatch<null>(`/users/${userId}`, data)
}

type UseSetPasswordOptions = {
	mutationConfig?: MutationConfig<typeof setPasswordUser>
}

export const useSetPasswordUser = ({ mutationConfig }: UseSetPasswordOptions = {}) => {
	const queryClient = useQueryClient()

	const { onSettled, ...restConfig } = mutationConfig || {}

	return useMutation({
		onSettled: (...args) => {
			queryClient.invalidateQueries({
				queryKey: getUsersQueryOptions().queryKey,
			})
			onSettled?.(...args)
		},
		...restConfig,
		mutationFn: setPasswordUser,
	})
}
