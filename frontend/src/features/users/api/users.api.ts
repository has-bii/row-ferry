import type { User } from "@/features/auth/api/auth.api"
import { apiDelete, apiGet, apiPatch, apiPost } from "@/lib/api-client"

export type { User }

export type CreateUserRequest = Pick<User, "email" | "name" | "role"> & { password: string }

export type UpdateUserRequest = Pick<User, "name" | "role">

export type SetUserPasswordRequest = { password: string }

export const listUsers = () => apiGet<User[]>("/users")

export const createUser = (body: CreateUserRequest) => apiPost<User>("/users", body)

export const updateUser = (id: string, body: UpdateUserRequest) =>
	apiPatch<User>(`/users/${id}`, body)

export const setUserPassword = (id: string, body: SetUserPasswordRequest) =>
	apiPatch<User>(`/users/${id}`, body)

export const deleteUser = (id: string) => apiDelete<null>(`/users/${id}`)
