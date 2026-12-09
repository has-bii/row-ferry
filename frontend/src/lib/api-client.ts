import axios, { type AxiosError } from "axios"
import { z } from "zod"
import { ApiError } from "./api-error"
import { env } from "./env"

const errorEnvelope = z.object({
	error: z.object({
		status: z.number(),
		code: z.string(),
		title: z.string(),
		message: z.string(),
		details: z.record(z.string(), z.string()).optional(),
	}),
})

function toApiError(error: AxiosError): ApiError {
	if (!error.response) {
		return new ApiError({
			status: 0,
			code: "network_error",
			title: "Can't reach RowFerry",
			message: "Check your connection and try again.",
		})
	}
	const envelope = errorEnvelope.safeParse(error.response.data)
	if (envelope.success) return new ApiError(envelope.data.error)
	return new ApiError({
		status: error.response.status,
		code: "unexpected_response",
		title: "Something went wrong",
		message: "The server sent an unexpected response. Try again.",
	})
}

type Envelope<T> = { data: T } | undefined

const client = axios.create({
	baseURL: env.apiUrl,
	withCredentials: true,
})

client.interceptors.response.use(undefined, (error: AxiosError) =>
	Promise.reject(toApiError(error)),
)

/** Resolves to the envelope's inner `data`; rejects with an `ApiError`. */
export async function apiGet<T>(url: string): Promise<T> {
	const response = await client.get<Envelope<T>>(url)
	return response.data?.data as T
}

/** Resolves to the envelope's inner `data` (undefined for 204); rejects with an `ApiError`. */
export async function apiPost<T>(url: string, body?: unknown): Promise<T> {
	const response = await client.post<Envelope<T>>(url, body)
	return response.data?.data as T
}

/** Resolves to the envelope's inner `data`; rejects with an `ApiError`. */
export async function apiPatch<T>(url: string, body?: unknown): Promise<T> {
	const response = await client.patch<Envelope<T>>(url, body)
	return response.data?.data as T
}

/** Resolves to the envelope's inner `data` (undefined for 204); rejects with an `ApiError`. */
export async function apiDelete<T>(url: string): Promise<T> {
	const response = await client.delete<Envelope<T>>(url)
	return response.data?.data as T
}
