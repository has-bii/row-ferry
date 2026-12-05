import type { User } from "@/features/auth/api/auth.api"
import { apiGet, apiPatch } from "@/lib/api-client"

export type { User }

export type UpdateUserInput = { id: string; name: string; role: User["role"] }

export const listUsers = () => apiGet<User[]>("/users")

export const updateUser = ({ id, ...body }: UpdateUserInput) => apiPatch<User>(`/users/${id}`, body)
