import { screen, within } from "@testing-library/react"
import { http } from "msw"
import { describe, expect, it } from "vitest"
import { renderApp } from "./render-app"
import { apiUrl, envelope, server, signedInUser } from "./server"

const navigation = async () => within(await screen.findByRole("navigation", { name: /main/i }))

describe("sidebar", () => {
	it("shows Projects and Users to an Admin, with Projects marked current on /", async () => {
		server.use(http.get(apiUrl("/auth/me"), () => envelope({ ...signedInUser, role: "admin" })))
		renderApp("/")

		const nav = await navigation()
		expect(nav.getByRole("link", { name: "Projects" })).toHaveAttribute("aria-current", "page")
		expect(nav.getByRole("link", { name: "Users" })).not.toHaveAttribute("aria-current")
	})

	it("hides Users from a Member", async () => {
		server.use(http.get(apiUrl("/auth/me"), () => envelope({ ...signedInUser, role: "member" })))
		renderApp("/")

		const nav = await navigation()
		expect(nav.getByRole("link", { name: "Projects" })).toBeInTheDocument()
		expect(nav.queryByRole("link", { name: "Users" })).not.toBeInTheDocument()
	})

	it("shows the RowFerry logo", async () => {
		server.use(http.get(apiUrl("/auth/me"), () => envelope(signedInUser)))
		renderApp("/")

		await navigation()
		expect(within(screen.getByRole("complementary")).getByText("RowFerry")).toBeInTheDocument()
	})

	it("shows the signed-in User's name, email and Role in a menu button", async () => {
		server.use(http.get(apiUrl("/auth/me"), () => envelope({ ...signedInUser, role: "admin" })))
		renderApp("/")

		await navigation()
		const sidebar = within(screen.getByRole("complementary"))
		const card = sidebar.getByRole("button", { name: new RegExp(signedInUser.name) })
		expect(card).toHaveTextContent(signedInUser.email)
		expect(card).toHaveTextContent("Admin")
	})
})
