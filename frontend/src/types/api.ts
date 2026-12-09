export type Role = "admin" | "member"

export type User = {
	id: string
	email: string
	name: string
	role: Role
	createdAt: string
}
