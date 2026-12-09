import { useMutation, useQueryClient } from "@tanstack/react-query"
import z from "zod"
import {
	confirmPasswordSchema,
	nameSchema,
	passwordSchema,
	passwordsMatch,
	roleSchema,
} from "@/features/users/schema/user.schema"
import { apiPost } from "@/lib/api-client"
import type { MutationConfig } from "@/lib/query-client"
import type { User } from "@/types/api"
import { getUsersQueryOptions } from "./get-users"

export const createUserInputSchema = z
	.object({
		name: nameSchema,
		email: z
			.string()
			.trim()
			.min(1, "Email is required")
			.pipe(z.email("Enter a valid email address")),
		role: roleSchema,
		password: passwordSchema,
		confirmPassword: confirmPasswordSchema,
	})
	.superRefine(passwordsMatch)

export type CreateUserInput = z.infer<typeof createUserInputSchema>

type CreateUserArgs = {
	data: CreateUserInput
}

export const createUser = ({ data: { confirmPassword, ...data } }: CreateUserArgs) => {
	return apiPost<User>("/users", data)
}

type UseCreateUserOptions = {
	mutationConfig?: MutationConfig<typeof createUser>
}

export const useCreateUser = ({ mutationConfig }: UseCreateUserOptions = {}) => {
	const queryClient = useQueryClient()

	const { onSettled, ...restConfig } = mutationConfig || {}

	return useMutation({
		onSettled: (...args) => {
			queryClient.invalidateQueries({ queryKey: getUsersQueryOptions().queryKey })
			onSettled?.(...args)
		},
		...restConfig,
		mutationFn: createUser,
	})
}
