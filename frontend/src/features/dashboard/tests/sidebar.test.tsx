import { screen, within } from "@testing-library/react"
import { http } from "msw"
import { describe, expect, it } from "vitest"
import { renderApp } from "@/test/render-app"
import { apiUrl, envelope, server, signedInUser } from "@/test/server"

const navigation = async () => within(await screen.findByRole("navigation", { name: /main/i }))

describe("sidebar", () => {
	it("lists Dashboard, Projects, Connections and Users to an Admin, with Dashboard marked current on /", async () => {
		server.use(http.get(apiUrl("/auth/me"), () => envelope({ ...signedInUser, role: "admin" })))
		renderApp("/")

		const nav = await navigation()
		const links = nav.getAllByRole("link").map((link) => link.textContent)
		expect(links).toEqual(["Dashboard", "Projects", "Connections", "Users"])
		expect(nav.getByRole("link", { name: "Dashboard" })).toHaveAttribute("aria-current", "page")
		expect(nav.getByRole("link", { name: "Projects" })).not.toHaveAttribute("aria-current")
	})

	it("marks Projects current on /projects", async () => {
		server.use(http.get(apiUrl("/auth/me"), () => envelope(signedInUser)))
		renderApp("/projects")

		const nav = await navigation()
		expect(await nav.findByRole("link", { name: "Projects" })).toHaveAttribute(
			"aria-current",
			"page",
		)
		expect(nav.getByRole("link", { name: "Dashboard" })).not.toHaveAttribute("aria-current")
	})

	it.each([
		["/connections", "Connections"],
		["/users", "Users"],
	])("marks the item current on %s", async (url, name) => {
		server.use(http.get(apiUrl("/auth/me"), () => envelope({ ...signedInUser, role: "admin" })))
		renderApp(url)

		const nav = await navigation()
		expect(await nav.findByRole("link", { name })).toHaveAttribute("aria-current", "page")
	})

	it("hides Users from a Member", async () => {
		server.use(http.get(apiUrl("/auth/me"), () => envelope({ ...signedInUser, role: "member" })))
		renderApp("/")

		const nav = await navigation()
		expect(nav.getByRole("link", { name: "Dashboard" })).toBeInTheDocument()
		expect(nav.getByRole("link", { name: "Projects" })).toBeInTheDocument()
		expect(nav.getByRole("link", { name: "Connections" })).toBeInTheDocument()
		expect(nav.queryByRole("link", { name: "Users" })).not.toBeInTheDocument()
	})

	it("shows the RowFerry logo", async () => {
		server.use(http.get(apiUrl("/auth/me"), () => envelope(signedInUser)))
		renderApp("/")

		await navigation()
		expect(within(screen.getByRole("complementary")).getByText("RowFerry")).toBeInTheDocument()
	})

	it("shows the signed-in User's name and email, without the Role, in a menu button", async () => {
		server.use(http.get(apiUrl("/auth/me"), () => envelope({ ...signedInUser, role: "admin" })))
		renderApp("/")

		await navigation()
		const sidebar = within(screen.getByRole("complementary"))
		const card = sidebar.getByRole("button", { name: new RegExp(signedInUser.name) })
		expect(card).toHaveTextContent(signedInUser.email)
		expect(card).not.toHaveTextContent("Admin")
	})
})
