import { waitFor } from "@testing-library/react"
import { delay, HttpResponse, http } from "msw"
import { expect } from "vitest"
import { apiUrl, envelope, meReturnsUser, server, signedInUser } from "@/test/server"
import type { User } from "@/types/api"

export const makeUser = (overrides: Partial<User> = {}): User => ({
	id: "1c7a0e2d-0000-7000-8000-000000000001",
	email: "user@example.com",
	name: "Test User",
	role: "member",
	createdAt: "2026-01-01T12:00:00Z",
	...overrides,
})

export const me = makeUser({ ...signedInUser, role: "admin", createdAt: "2026-01-12T12:00:00Z" })

export const grace = makeUser({
	id: "1c7a0e2d-0000-7000-8000-000000000002",
	email: "grace@example.com",
	name: "Grace Hopper",
	role: "admin",
	createdAt: "2026-02-03T12:00:00Z",
})

export const userUrl = (user: User) => apiUrl(`/users/${user.id}`)

export const inFlight = (method: "post" | "patch" | "delete", url: string) => {
	let requested = false
	server.use(
		http[method](url, async () => {
			requested = true
			await delay("infinite")
			return HttpResponse.json({})
		}),
	)
	return { arrived: () => waitFor(() => expect(requested).toBe(true)) }
}

export const usersServer = (
	initial: unknown[],
	{ listError }: { listError?: () => Response } = {},
) => {
	const state = { users: initial, listCalls: 0, listError }
	server.use(
		meReturnsUser(),
		http.get(apiUrl("/users"), () => {
			state.listCalls += 1
			return state.listError ? state.listError() : envelope(state.users)
		}),
		http.get(apiUrl("/users/:id"), ({ params }) => {
			const found = (state.users as User[]).find((user) => user.id === params.id)
			return found ? envelope(found) : HttpResponse.error()
		}),
	)
	return state
}
