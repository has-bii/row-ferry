import { apiGet, apiPost } from "@/lib/api-client"

export type User = {
	id: string
	email: string
	name: string
	role: "admin" | "member"
	createdAt: string
}

export type SignInRequest = {
	email: string
	password: string
}

export const getMe = () => apiGet<User>("/auth/me")

export const signIn = (body: SignInRequest) => apiPost<User>("/auth/login", body)

export const signOut = () => apiPost<void>("/auth/logout")
