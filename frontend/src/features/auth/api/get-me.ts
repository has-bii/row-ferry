import { queryOptions } from "@tanstack/react-query"
import { api } from "@/lib/api-client"
import type { User } from "@/types/api"

export const getMe = () => {
	return api<User>({ method: "get", url: "/auth/me" })
}

export const getMeQueryOptions = () => {
	return queryOptions({
		queryKey: ["auth", "me"],
		queryFn: getMe,
	})
}
