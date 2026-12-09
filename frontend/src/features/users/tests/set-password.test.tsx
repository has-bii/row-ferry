import { screen, waitFor, within } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { delay, HttpResponse, http } from "msw"
import { describe, expect, it } from "vitest"
import { renderApp } from "@/test/render-app"
import { envelope, errorEnvelope, server } from "@/test/server"
import { grace, me, usersServer, userUrl } from "./fixtures"

const graceUrl = userUrl(grace)

const fillPasswords = async (
	user: ReturnType<typeof userEvent.setup>,
	dialog: ReturnType<typeof within>,
	password: string,
	confirmPassword = password,
) => {
	await user.type(dialog.getByLabelText("New password"), password)
	await user.type(dialog.getByLabelText("Confirm new password"), confirmPassword)
}

const openDialog = async () => {
	const user = userEvent.setup()
	await user.click(await screen.findByRole("button", { name: "Actions for Grace Hopper" }))
	await user.click(await screen.findByRole("menuitem", { name: "Set password" }))
	const dialog = within(await screen.findByRole("dialog", { name: "Set password" }))
	return { user, dialog }
}

describe("users: set password", () => {
	it("sends only the new password, closes the dialog and refetches the list", async () => {
		const users = usersServer([me, grace])
		let body: unknown
		server.use(
			http.patch(graceUrl, async ({ request }) => {
				body = await request.json()
				return envelope(grace)
			}),
		)
		renderApp("/users")
		const { user, dialog } = await openDialog()

		expect(
			dialog.getByText(
				"Set a new password for Grace Hopper. They stay signed in on their current Sessions.",
			),
		).toBeInTheDocument()
		await fillPasswords(user, dialog, "correct horse")
		const before = users.listCalls
		await user.click(dialog.getByRole("button", { name: "Set password" }))

		await waitFor(() => expect(screen.queryByRole("dialog")).not.toBeInTheDocument())
		expect(body).toEqual({ password: "correct horse" })
		await waitFor(() => expect(users.listCalls).toBeGreaterThan(before))
	})

	it("disables the field and shows the saving state while the request is in flight", async () => {
		usersServer([me, grace])
		server.use(
			http.patch(graceUrl, async () => {
				await delay("infinite")
				return HttpResponse.json({})
			}),
		)
		renderApp("/users")
		const { user, dialog } = await openDialog()

		await fillPasswords(user, dialog, "correct horse")
		await user.click(dialog.getByRole("button", { name: "Set password" }))

		const submit = await dialog.findByRole("button", { name: /set password/i, busy: true })
		expect(submit).toBeDisabled()
		expect(dialog.getByLabelText("New password")).toBeDisabled()
	})

	it("shows a field error for a password that is too short without calling the server", async () => {
		let called = false
		usersServer([me, grace])
		server.use(
			http.patch(graceUrl, () => {
				called = true
				return envelope(grace)
			}),
		)
		renderApp("/users")
		const { user, dialog } = await openDialog()

		await fillPasswords(user, dialog, "short")
		await user.click(dialog.getByRole("button", { name: "Set password" }))

		expect(await dialog.findByText("Password must be 8 to 64 characters.")).toBeInTheDocument()
		expect(called).toBe(false)
	})

	it("shows a mismatch error under Confirm new password without calling the server", async () => {
		let called = false
		usersServer([me, grace])
		server.use(
			http.patch(graceUrl, () => {
				called = true
				return envelope(grace)
			}),
		)
		renderApp("/users")
		const { user, dialog } = await openDialog()

		await fillPasswords(user, dialog, "correct horse", "correct horsf")
		await user.click(dialog.getByRole("button", { name: "Set password" }))

		expect(await dialog.findByText("Passwords don't match.")).toBeInTheDocument()
		expect(called).toBe(false)
	})

	it("shows the server's field detail under the field and the alert", async () => {
		usersServer([me, grace])
		server.use(
			http.patch(graceUrl, () =>
				errorEnvelope({
					status: 422,
					code: "validation_failed",
					title: "Check the highlighted fields.",
					message: "Some fields are invalid.",
					details: { password: "Password is too common." },
				}),
			),
		)
		renderApp("/users")
		const { user, dialog } = await openDialog()

		await fillPasswords(user, dialog, "password123")
		await user.click(dialog.getByRole("button", { name: "Set password" }))

		expect(await dialog.findByText("Password is too common.")).toBeInTheDocument()
		expect(
			within(dialog.getByRole("alert")).getByText("Check the highlighted fields."),
		).toBeInTheDocument()
	})

	it("shows a server error as an alert, keeps the dialog open and refetches the list", async () => {
		const users = usersServer([me, grace])
		server.use(
			http.patch(graceUrl, () =>
				errorEnvelope({
					status: 404,
					code: "user_not_found",
					title: "User not found.",
					message: "This User no longer exists.",
				}),
			),
		)
		renderApp("/users")
		const { user, dialog } = await openDialog()

		await fillPasswords(user, dialog, "correct horse")
		const before = users.listCalls
		await user.click(dialog.getByRole("button", { name: "Set password" }))

		const alert = await dialog.findByRole("alert")
		expect(within(alert).getByText("User not found.")).toBeInTheDocument()
		expect(within(alert).getByText("This User no longer exists.")).toBeInTheDocument()
		expect(screen.getByRole("dialog", { name: "Set password" })).toBeInTheDocument()
		await waitFor(() => expect(users.listCalls).toBeGreaterThan(before))
	})
})
