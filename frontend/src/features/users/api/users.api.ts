import type { User } from "@/features/auth/api/auth.api"
import { apiDelete, apiGet } from "@/lib/api-client"

export type { User }

export const listUsers = () => apiGet<User[]>("/users")

export const deleteUser = (id: string) => apiDelete<null>(`/users/${id}`)
