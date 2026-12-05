import { screen } from "@testing-library/react"
import { http } from "msw"
import { describe, expect, it } from "vitest"
import { renderApp } from "./render-app"
import { apiUrl, envelope, server, signedInUser } from "./server"

describe("dashboard", () => {
	it("shows the counts, Recent Runs and Failing Transfers sections with empty states", async () => {
		server.use(http.get(apiUrl("/auth/me"), () => envelope(signedInUser)))
		renderApp("/")

		expect(await screen.findByRole("heading", { level: 1, name: "Dashboard" })).toBeInTheDocument()
		for (const label of ["Projects", "Connections", "Transfers", "Runs in the last 24h"]) {
			expect(screen.getByRole("heading", { level: 2, name: label })).toBeInTheDocument()
		}
		expect(screen.getByRole("heading", { name: "Recent Runs" })).toBeInTheDocument()
		expect(screen.getByText("No Runs yet.")).toBeInTheDocument()
		expect(screen.getByRole("heading", { name: "Failing Transfers" })).toBeInTheDocument()
		expect(screen.getByText("No Failing Transfers.")).toBeInTheDocument()
	})
})
