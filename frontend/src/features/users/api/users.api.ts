import type { User } from "@/features/auth/api/auth.api"
import { apiGet, apiPost } from "@/lib/api-client"

export type { User }

export type CreateUserRequest = Pick<User, "email" | "name" | "role"> & { password: string }

export const listUsers = () => apiGet<User[]>("/users")

export const createUser = (body: CreateUserRequest) => apiPost<User>("/users", body)
