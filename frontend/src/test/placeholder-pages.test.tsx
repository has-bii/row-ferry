import { screen, waitFor } from "@testing-library/react"
import { http } from "msw"
import { describe, expect, it } from "vitest"
import { renderApp } from "./render-app"
import { apiUrl, envelope, server, signedInUser } from "./server"

describe("pages in development", () => {
	it.each([
		["/projects", "Projects", "Group your Transfers into Projects."],
		["/connections", "Connections", "Manage public Connections every Project can use."],
		["/users", "Users", "Create Users, change their Role, and reset passwords."],
		["/account", "Account", "Change your password."],
	])(
		"%s shows its heading, an In development badge and what's coming",
		async (url, title, description) => {
			server.use(http.get(apiUrl("/auth/me"), () => envelope({ ...signedInUser, role: "admin" })))
			renderApp(url)

			expect(await screen.findByRole("heading", { level: 1, name: title })).toBeInTheDocument()
			expect(screen.getByText("In development")).toBeInTheDocument()
			expect(screen.getByText(description)).toBeInTheDocument()
		},
	)

	it("redirects a Member from /users to /", async () => {
		server.use(http.get(apiUrl("/auth/me"), () => envelope({ ...signedInUser, role: "member" })))
		const { router } = renderApp("/users")

		await waitFor(() => expect(router.state.location.pathname).toBe("/"))
		expect(await screen.findByRole("heading", { level: 1, name: "Dashboard" })).toBeInTheDocument()
	})
})
