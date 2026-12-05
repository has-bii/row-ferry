import type { User } from "@/features/auth/api/auth.api"
import { apiDelete, apiGet, apiPatch } from "@/lib/api-client"

export type { User }

export const listUsers = () => apiGet<User[]>("/users")

export const deleteUser = (id: string) => apiDelete<null>(`/users/${id}`)

export type SetPasswordRequest = { password: string }

export const setUserPassword = (id: string, body: SetPasswordRequest) =>
	apiPatch<User>(`/users/${id}`, body)
