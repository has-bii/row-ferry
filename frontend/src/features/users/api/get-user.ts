import { queryOptions } from "@tanstack/react-query"
import { api } from "@/lib/api-client"
import type { User } from "@/types/api"

type GetUserArgs = {
	userId: string
}

export const getUser = ({ userId }: GetUserArgs) => {
	return api<User>({ method: "get", url: `/users/${userId}` })
}

export const getUserQueryOptions = (userId: string) => {
	return queryOptions({
		queryKey: ["users", userId],
		queryFn: () => getUser({ userId }),
	})
}
