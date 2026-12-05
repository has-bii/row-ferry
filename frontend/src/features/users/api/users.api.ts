import type { User } from "@/features/auth/api/auth.api"
import { apiGet } from "@/lib/api-client"

export type { User }

export const listUsers = () => apiGet<User[]>("/users")
