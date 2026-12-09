import { screen, waitFor } from "@testing-library/react"
import { describe, expect, it } from "vitest"
import { renderApp } from "@/test/render-app"
import { meReturnsUnauthorized, meReturnsUser, server } from "@/test/server"

describe("session guard", () => {
	it("sends a User without a Session from / to /sign-in", async () => {
		server.use(meReturnsUnauthorized())
		const { router } = renderApp("/")
		await waitFor(() => expect(router.state.location.pathname).toBe("/sign-in"))
		expect(await screen.findByRole("heading", { name: /sign in/i })).toBeInTheDocument()
	})

	it("shows the Dashboard to a User with a Session", async () => {
		server.use(meReturnsUser())
		const { router } = renderApp("/")
		expect(await screen.findByRole("heading", { name: "Dashboard" })).toBeInTheDocument()
		expect(router.state.location.pathname).toBe("/")
	})

	it("sends a User whose Session expired to /sign-in on the next protected navigation", async () => {
		server.use(meReturnsUser())
		const { router } = renderApp("/")
		expect(await screen.findByRole("heading", { name: "Dashboard" })).toBeInTheDocument()
		server.use(meReturnsUnauthorized())
		await router.navigate({ to: "/" })
		await waitFor(() => expect(router.state.location.pathname).toBe("/sign-in"))
	})
})
