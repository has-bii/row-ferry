import { useMutation, useQueryClient } from "@tanstack/react-query"
import { z } from "zod"
import { api } from "@/lib/api-client"
import type { MutationConfig } from "@/lib/query-client"
import type { User } from "@/types/api"
import { getMeQueryOptions } from "./get-me"

export const signInInputSchema = z.object({
	email: z.string().min(1, "Email is required.").pipe(z.email("Enter a valid email address.")),
	password: z.string().min(1, "Password is required."),
})

export type SignInInput = z.infer<typeof signInInputSchema>

type SignInArgs = {
	data: SignInInput
}

export const signIn = ({ data }: SignInArgs) => {
	return api<User>({ method: "post", url: "/auth/login", data })
}

type UseSignInOptions = {
	mutationConfig?: MutationConfig<typeof signIn>
}

export const useSignIn = ({ mutationConfig }: UseSignInOptions = {}) => {
	const queryClient = useQueryClient()

	const { onSuccess, ...restConfig } = mutationConfig || {}

	return useMutation({
		onSuccess: (...args) => {
			queryClient.setQueryData(getMeQueryOptions().queryKey, args[0])
			onSuccess?.(...args)
		},
		...restConfig,
		mutationFn: signIn,
	})
}
