import { useMutation, useQueryClient } from "@tanstack/react-query"
import z from "zod"
import { api } from "@/lib/api-client"
import type { MutationConfig } from "@/lib/query-client"
import type { User } from "@/types/api"
import { confirmPasswordSchema, passwordSchema, passwordsMatch } from "../schema/user.schema"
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
	return api<User>({ method: "patch", url: `/users/${userId}`, data })
}

type UseSetPasswordUserOptions = {
	mutationConfig?: MutationConfig<typeof setPasswordUser>
}

export const useSetPasswordUser = ({ mutationConfig }: UseSetPasswordUserOptions = {}) => {
	const queryClient = useQueryClient()

	const { onSettled, ...restConfig } = mutationConfig || {}

	return useMutation({
		onSettled: (...args) => {
			queryClient.invalidateQueries({ queryKey: getUsersQueryOptions().queryKey })
			onSettled?.(...args)
		},
		...restConfig,
		mutationFn: setPasswordUser,
	})
}
