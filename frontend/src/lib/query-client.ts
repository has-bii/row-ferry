/** biome-ignore-all lint/suspicious/noExplicitAny: TODO: add the explanation */
import { QueryClient, type UseMutationOptions } from "@tanstack/react-query"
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

export type ApiFnReturnType<FnType extends (...args: any) => Promise<any>> = Awaited<
	ReturnType<FnType>
>

export type QueryConfig<T extends (...args: any[]) => any> = Omit<
	ReturnType<T>,
	"queryKey" | "queryFn"
>

export type MutationConfig<MutationFnType extends (...args: any) => Promise<any>> =
	UseMutationOptions<ApiFnReturnType<MutationFnType>, Error, Parameters<MutationFnType>[0]>
