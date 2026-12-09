import { queryOptions } from "@tanstack/react-query"
import { apiGet } from "@/lib/api-client"
import type { User } from "@/types/api"

export const getMe = () => {
	return apiGet<User>("/auth/me")
}

export const getMeQueryOptions = () => {
	return queryOptions({
		queryKey: ["auth", "me"],
		queryFn: getMe,
	})
}
