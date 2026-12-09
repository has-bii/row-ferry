import { screen, waitFor } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { HttpResponse, http } from "msw"
import { describe, expect, it } from "vitest"
import { renderApp } from "@/test/render-app"
import {
	apiUrl,
	envelope,
	errorEnvelope,
	meReturnsUnauthorized,
	meReturnsUser,
	server,
	signedInUser,
} from "@/test/server"

async function fillAndSubmit(email: string, password: string) {
	const user = userEvent.setup()
	const emailInput = await screen.findByLabelText("Email")
	if (email) await user.type(emailInput, email)
	if (password) await user.type(screen.getByLabelText("Password"), password)
	await user.click(screen.getByRole("button", { name: "Sign in" }))
}

describe("auth: sign-in", () => {
	it("lands a User with valid credentials on /", async () => {
		server.use(
			meReturnsUnauthorized(),
			http.post(apiUrl("/auth/login"), () => {
				server.use(meReturnsUser())
				return envelope(signedInUser)
			}),
		)
		const { router } = renderApp("/sign-in")
		await fillAndSubmit("ada@example.com", "correct-horse")
		expect(await screen.findByRole("heading", { name: "Dashboard" })).toBeInTheDocument()
		expect(router.state.location.pathname).toBe("/")
	})

	it("shows required-field errors on an empty submit and sends no request", async () => {
		let requests = 0
		server.use(
			meReturnsUnauthorized(),
			http.post(apiUrl("/auth/login"), () => {
				requests++
				return envelope(signedInUser)
			}),
		)
		renderApp("/sign-in")
		await fillAndSubmit("", "")
		expect(await screen.findByText("Email is required.")).toBeInTheDocument()
		expect(screen.getByText("Password is required.")).toBeInTheDocument()
		expect(requests).toBe(0)
	})

	it("shows server field details under their inputs alongside the alert", async () => {
		server.use(
			meReturnsUnauthorized(),
			http.post(apiUrl("/auth/login"), () =>
				errorEnvelope({
					status: 422,
					code: "validation_failed",
					title: "Check the form",
					message: "Some fields need attention.",
					details: { email: "This email is not allowed.", password: "Password is too long." },
				}),
			),
		)
		renderApp("/sign-in")
		await fillAndSubmit("ada@example.com", "correct-horse")
		expect(await screen.findByText("This email is not allowed.")).toBeInTheDocument()
		expect(screen.getByText("Password is too long.")).toBeInTheDocument()
		expect(screen.getByRole("alert")).toHaveTextContent("Check the form")
	})

	it("shows the alert when server details name no form field", async () => {
		server.use(
			meReturnsUnauthorized(),
			http.post(apiUrl("/auth/login"), () =>
				errorEnvelope({
					status: 422,
					code: "validation_failed",
					title: "Check the request",
					message: "The request could not be processed.",
					details: { tenant: "Unknown tenant." },
				}),
			),
		)
		renderApp("/sign-in")
		await fillAndSubmit("ada@example.com", "correct-horse")
		const alert = await screen.findByRole("alert")
		expect(alert).toHaveTextContent("Check the request")
		expect(alert).toHaveTextContent("The request could not be processed.")
	})

	it("shows the server's title and message for wrong credentials", async () => {
		server.use(
			meReturnsUnauthorized(),
			http.post(apiUrl("/auth/login"), () =>
				errorEnvelope({
					status: 401,
					code: "invalid_credentials",
					title: "Email or password is incorrect.",
					message: "Check your email and password, then try again.",
				}),
			),
		)
		renderApp("/sign-in")
		await fillAndSubmit("ada@example.com", "wrong")
		const alert = await screen.findByRole("alert")
		expect(alert).toHaveTextContent("Email or password is incorrect.")
		expect(alert).toHaveTextContent("Check your email and password, then try again.")
	})

	it("shows the client-side alert when the server can't be reached", async () => {
		server.use(
			meReturnsUnauthorized(),
			http.post(apiUrl("/auth/login"), () => HttpResponse.error()),
		)
		renderApp("/sign-in")
		await fillAndSubmit("ada@example.com", "correct-horse")
		const alert = await screen.findByRole("alert")
		expect(alert).toHaveTextContent("Can't reach RowFerry")
		expect(alert).toHaveTextContent("Check your connection and try again.")
	})

	it("sends a signed-in User from /sign-in to /", async () => {
		server.use(meReturnsUser())
		const { router } = renderApp("/sign-in")
		expect(await screen.findByRole("heading", { name: "Dashboard" })).toBeInTheDocument()
		await waitFor(() => expect(router.state.location.pathname).toBe("/"))
	})
})
