import { screen } from "@testing-library/react"
import { http } from "msw"
import { describe, expect, it } from "vitest"
import { renderApp } from "./render-app"
import { apiUrl, envelope, server, signedInUser } from "./server"

describe("/projects", () => {
	it("shows the empty state with a New button", async () => {
		server.use(http.get(apiUrl("/auth/me"), () => envelope(signedInUser)))
		renderApp("/projects")

		expect(await screen.findByRole("heading", { level: 1, name: "Projects" })).toBeInTheDocument()
		expect(
			screen.getByText(
				"A Project groups the Transfers that move records between your Connections on a schedule.",
			),
		).toBeInTheDocument()
		expect(screen.getByText("0 Projects")).toBeInTheDocument()
		expect(screen.getByText("Create a Project")).toBeInTheDocument()
		expect(
			screen.getByText("Create your first Project to start adding Transfers."),
		).toBeInTheDocument()
		expect(screen.getByRole("button", { name: "New" })).toBeInTheDocument()
		expect(screen.queryByText("In development")).not.toBeInTheDocument()
	})
})
