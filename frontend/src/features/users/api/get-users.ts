import { queryOptions } from "@tanstack/react-query"
import { apiGet } from "@/lib/api-client"
import type { User } from "@/types/api"

export const getUsers = () => {
	return apiGet<User[]>("/users")
}

export const getUsersQueryOptions = () => {
	return queryOptions({
		queryKey: ["users"],
		queryFn: getUsers,
	})
}
