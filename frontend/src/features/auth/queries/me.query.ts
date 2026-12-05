import { queryOptions } from "@tanstack/react-query"
import { getMe } from "../api/auth.api"

export const meQueryOptions = () =>
	queryOptions({
		queryKey: ["auth", "me"],
		queryFn: getMe,
	})
