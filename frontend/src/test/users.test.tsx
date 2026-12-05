import { screen, waitFor, within } from "@testing-library/react"
import { delay, http } from "msw"
import { describe, expect, it } from "vitest"
import { renderApp } from "./render-app"
import { apiUrl, envelope, meReturnsUser, server, signedInUser } from "./server"

const grace = {
	id: "1c7a0e2d-0000-7000-8000-000000000002",
	email: "grace@example.com",
	name: "Grace Hopper",
	role: "admin",
	createdAt: "2026-02-03T12:00:00Z",
}

const alan = {
	id: "1c7a0e2d-0000-7000-8000-000000000003",
	email: "alan@example.com",
	name: "Alan Turing",
	role: "member",
	createdAt: "2026-03-04T12:00:00Z",
}

const me = { ...signedInUser, createdAt: "2026-01-12T12:00:00Z" }

const usersReturn = (users: unknown[]) => http.get(apiUrl("/users"), () => envelope(users))

const rowFor = async (name: string) => {
	const table = within(await screen.findByRole("table", { name: "Users" }))
	const cell = await table.findByText(name)
	const row = cell.closest("tr")
	if (!(row instanceof HTMLElement)) throw new Error(`no row for ${name}`)
	return within(row)
}

describe("users page", () => {
	it("lists every User with name, email, Role, created date and the count", async () => {
		server.use(meReturnsUser(), usersReturn([me, grace, alan]))
		renderApp("/users")

		expect(await screen.findByRole("heading", { level: 1, name: "Users" })).toBeInTheDocument()
		expect(
			screen.getByText("Create Users, change their Role, and set passwords."),
		).toBeInTheDocument()
		expect(await screen.findByText("3 Users")).toBeInTheDocument()

		const graceRow = await rowFor("Grace Hopper")
		expect(graceRow.getByText("grace@example.com")).toBeInTheDocument()
		expect(graceRow.getByText("Admin")).toBeInTheDocument()
		expect(graceRow.getByText("Feb 3, 2026")).toBeInTheDocument()

		const alanRow = await rowFor("Alan Turing")
		expect(alanRow.getByText("Member")).toBeInTheDocument()
		expect(alanRow.getByText("Mar 4, 2026")).toBeInTheDocument()
	})

	it("marks the Admin's own row You and gives it no row menu, while others have one", async () => {
		server.use(meReturnsUser(), usersReturn([me, grace, alan]))
		renderApp("/users")

		const ownRow = await rowFor(me.email)
		expect(ownRow.getByText("You")).toBeInTheDocument()
		expect(ownRow.queryByRole("button", { name: /actions/i })).not.toBeInTheDocument()

		const graceRow = await rowFor("Grace Hopper")
		expect(graceRow.queryByText("You")).not.toBeInTheDocument()
		expect(graceRow.getByRole("button", { name: "Actions for Grace Hopper" })).toBeInTheDocument()
	})

	it("says the count in the singular for one User", async () => {
		server.use(meReturnsUser(), usersReturn([me]))
		renderApp("/users")

		expect(await screen.findByText("1 User")).toBeInTheDocument()
	})

	it("shows a loading state while the list loads", async () => {
		server.use(
			meReturnsUser(),
			http.get(apiUrl("/users"), async () => {
				await delay("infinite")
				return envelope([])
			}),
		)
		renderApp("/users")

		expect(await screen.findByText("Loading Users...")).toBeInTheDocument()
		expect(screen.queryByText(/^\d+ Users?$/)).not.toBeInTheDocument()
	})

	it("redirects a Member to the dashboard and hides the sidebar entry", async () => {
		server.use(http.get(apiUrl("/auth/me"), () => envelope({ ...signedInUser, role: "member" })))
		const { router } = renderApp("/users")

		await waitFor(() => expect(router.state.location.pathname).toBe("/"))
		const nav = within(await screen.findByRole("navigation", { name: /main/i }))
		expect(nav.queryByRole("link", { name: "Users" })).not.toBeInTheDocument()
	})
})
