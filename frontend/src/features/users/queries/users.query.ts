import { queryOptions } from "@tanstack/react-query"
import { listUsers } from "../api/users.api"

export const usersQueryOptions = () =>
	queryOptions({
		queryKey: ["users"],
		queryFn: listUsers,
	})
