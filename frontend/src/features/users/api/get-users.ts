import { queryOptions } from "@tanstack/react-query"
import { api } from "@/lib/api-client"
import type { User } from "@/types/api"

export const getUsers = () => {
	return api<User[]>({ method: "get", url: "/users" })
}

export const getUsersQueryOptions = () => {
	return queryOptions({
		queryKey: ["users"],
		queryFn: getUsers,
	})
}
