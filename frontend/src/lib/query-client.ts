import { QueryClient } from "@tanstack/react-query"
import { isApiError } from "./api-error"

const MAX_QUERY_RETRIES = 3

export function createQueryClient() {
	return new QueryClient({
		defaultOptions: {
			queries: {
				retry: (failureCount, error) => {
					if (isApiError(error) && error.status >= 400 && error.status < 500) return false
					return failureCount < MAX_QUERY_RETRIES
				},
			},
			mutations: { retry: false },
		},
	})
}
