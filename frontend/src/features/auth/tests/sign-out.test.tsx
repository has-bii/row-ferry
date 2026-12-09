import { screen, waitFor } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { http } from "msw"
import { describe, expect, it } from "vitest"
import { renderApp } from "@/test/render-app"
import { apiUrl, envelope, errorEnvelope, server, signedInUser } from "@/test/server"

async function signOutThroughUserMenu() {
	const user = userEvent.setup()
	await user.click(await screen.findByRole("button", { name: /ada lovelace/i }))
	await user.click(await screen.findByRole("menuitem", { name: "Sign out" }))
}

describe("auth: sign-out", () => {
	it("lands on /sign-in and asks for the me endpoint again on the next protected visit", async () => {
		let meRequests = 0
		let signedIn = true
		server.use(
			http.get(apiUrl("/auth/me"), () => {
				meRequests += 1
				return signedIn
					? envelope(signedInUser)
					: errorEnvelope({
							status: 401,
							code: "unauthenticated",
							title: "Sign in required",
							message: "Sign in to continue.",
						})
			}),
			http.post(apiUrl("/auth/logout"), () => {
				signedIn = false
				return envelope(null)
			}),
		)
		const { router } = renderApp("/")

		await signOutThroughUserMenu()
		await waitFor(() => expect(router.state.location.pathname).toBe("/sign-in"))

		const requestsAfterSignOut = meRequests
		await router.navigate({ to: "/" })
		await waitFor(() => expect(meRequests).toBeGreaterThan(requestsAfterSignOut))
		await waitFor(() => expect(router.state.location.pathname).toBe("/sign-in"))
	})

	it("lands on /sign-in even when the logout request fails", async () => {
		let signedIn = true
		const unauthenticated = () =>
			errorEnvelope({
				status: 401,
				code: "unauthenticated",
				title: "Sign in required",
				message: "Sign in to continue.",
			})
		server.use(
			http.get(apiUrl("/auth/me"), () => (signedIn ? envelope(signedInUser) : unauthenticated())),
			http.post(apiUrl("/auth/logout"), () => {
				signedIn = false
				return unauthenticated()
			}),
		)
		const { router } = renderApp("/")
		await signOutThroughUserMenu()
		await waitFor(() => expect(router.state.location.pathname).toBe("/sign-in"))
		expect(await screen.findByRole("heading", { name: /sign in/i })).toBeInTheDocument()
	})
})
