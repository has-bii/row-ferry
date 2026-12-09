import { screen } from "@testing-library/react"
import { http } from "msw"
import { describe, expect, it } from "vitest"
import { renderApp } from "@/test/render-app"
import { apiUrl, envelope, server, signedInUser } from "@/test/server"

describe("dashboard", () => {
	it("shows the counts, Recent Runs and Failing Transfers sections with empty states", async () => {
		server.use(http.get(apiUrl("/auth/me"), () => envelope(signedInUser)))
		renderApp("/")

		expect(await screen.findByRole("heading", { level: 1, name: "Dashboard" })).toBeInTheDocument()
		expect(screen.getAllByRole("term").map((term) => term.textContent)).toEqual([
			"Projects",
			"Connections",
			"Transfers",
			"Runs in the last 24h",
		])
		expect(screen.getAllByText("No data yet")).toHaveLength(4)
		expect(screen.getByRole("region", { name: "Recent Runs" })).toBeInTheDocument()
		expect(screen.getByText("No Runs yet.")).toBeInTheDocument()
		expect(screen.getByRole("region", { name: "Failing Transfers" })).toBeInTheDocument()
		expect(screen.getByText("No Failing Transfers.")).toBeInTheDocument()
	})
})
