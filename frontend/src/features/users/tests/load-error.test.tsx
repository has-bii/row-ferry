import { screen, waitFor, within } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { HttpResponse, http } from "msw"
import { afterEach, describe, expect, it, vi } from "vitest"
import { renderApp } from "@/test/render-app"
import { apiUrl, envelope, errorEnvelope, meReturnsUser, server } from "@/test/server"
import { grace, me } from "./fixtures"

const listFails = (response: () => Response) => {
	const state = { listCalls: 0, fail: true }
	server.use(
		meReturnsUser(),
		http.get(apiUrl("/users"), () => {
			state.listCalls += 1
			return state.fail ? response() : envelope([me, grace])
		}),
	)
	return state
}

const alert = () => screen.findByRole("alert")

describe("users: load error", () => {
	it("shows the Network error with Retry, and Retry loads the Users table", async () => {
		const state = listFails(() => HttpResponse.error())
		renderApp("/users")

		const message = within(await alert())
		expect(message.getByText("Can’t reach the server")).toBeInTheDocument()
		expect(message.getByText("Check your connection and try again.")).toBeInTheDocument()

		const callsBeforeRetry = state.listCalls
		state.fail = false
		await userEvent.click(screen.getByRole("button", { name: "Retry" }))

		expect(await screen.findByRole("table", { name: "Users" })).toBeInTheDocument()
		await screen.findByText("Grace Hopper")
		expect(state.listCalls).toBeGreaterThan(callsBeforeRetry)
		expect(screen.queryByRole("alert")).not.toBeInTheDocument()
	})

	it("shows the Server error with the API message and Retry", async () => {
		listFails(() =>
			errorEnvelope({
				status: 500,
				code: "internal_error",
				title: "Internal error",
				message: "The database is unavailable.",
			}),
		)
		renderApp("/users")

		const message = within(await alert())
		expect(message.getByText("Something went wrong on our end")).toBeInTheDocument()
		expect(message.getByText("The database is unavailable.")).toBeInTheDocument()
		expect(screen.getByRole("button", { name: "Retry" })).toBeInTheDocument()
	})

	it("shows the Forbidden error without Retry", async () => {
		listFails(() =>
			errorEnvelope({
				status: 403,
				code: "forbidden",
				title: "Forbidden",
				message: "You can't do that.",
			}),
		)
		renderApp("/users")

		const message = within(await alert())
		expect(message.getByText("You don’t have access")).toBeInTheDocument()
		expect(message.getByText("Ask an Admin for access.")).toBeInTheDocument()
		expect(screen.queryByRole("button", { name: "Retry" })).not.toBeInTheDocument()
	})

	it("shows the API title and message for a 404 without Retry", async () => {
		listFails(() =>
			errorEnvelope({
				status: 404,
				code: "route_not_found",
				title: "Page not found",
				message: "This endpoint doesn't exist.",
			}),
		)
		renderApp("/users")

		const message = within(await alert())
		expect(message.getByText("Page not found")).toBeInTheDocument()
		expect(message.getByText("This endpoint doesn't exist.")).toBeInTheDocument()
		expect(screen.queryByRole("button", { name: "Retry" })).not.toBeInTheDocument()
	})

	it("keeps the sidebar visible and Go home lands on the dashboard", async () => {
		listFails(() => HttpResponse.error())
		const { router } = renderApp("/users")

		await alert()
		expect(screen.getByRole("navigation", { name: /main/i })).toBeInTheDocument()

		await userEvent.click(screen.getByRole("link", { name: "Go home" }))
		await waitFor(() => expect(router.state.location.pathname).toBe("/"))
		expect(screen.queryByRole("alert")).not.toBeInTheDocument()
	})

	describe("outside development", () => {
		afterEach(() => {
			vi.unstubAllEnvs()
		})

		it("hides the error details", async () => {
			vi.stubEnv("DEV", false)
			listFails(() => HttpResponse.error())
			renderApp("/users")

			await alert()
			expect(screen.queryByText("Error details")).not.toBeInTheDocument()
		})
	})
})
