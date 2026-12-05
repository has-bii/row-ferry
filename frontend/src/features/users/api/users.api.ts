import type { User } from "@/features/auth/api/auth.api"
import { apiDelete, apiGet, apiPatch, apiPost } from "@/lib/api-client"

export type { User }

export type CreateUserRequest = Pick<User, "email" | "name" | "role"> & { password: string }

export type UpdateUserInput = { id: string; name: string; role: User["role"] }

export const listUsers = () => apiGet<User[]>("/users")

export const createUser = (body: CreateUserRequest) => apiPost<User>("/users", body)

export const updateUser = ({ id, ...body }: UpdateUserInput) => apiPatch<User>(`/users/${id}`, body)

export const deleteUser = (id: string) => apiDelete<null>(`/users/${id}`)

export type SetPasswordRequest = { password: string }

export const setUserPassword = (id: string, body: SetPasswordRequest) =>
	apiPatch<User>(`/users/${id}`, body)
