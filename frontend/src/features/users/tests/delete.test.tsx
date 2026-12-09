import { screen, waitFor, within } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { delay, http } from "msw"
import { describe, expect, it } from "vitest"
import { renderApp } from "@/test/render-app"
import { apiUrl, envelope, errorEnvelope, server } from "@/test/server"
import { grace, me, usersServer } from "./fixtures"

async function openDeleteDialog() {
	const user = userEvent.setup()
	renderApp("/users")
	await user.click(await screen.findByRole("button", { name: "Actions for Grace Hopper" }))
	await user.click(await screen.findByRole("menuitem", { name: "Delete" }))
	const dialog = await screen.findByRole("alertdialog", { name: "Delete Grace Hopper?" })
	return { user, dialog: within(dialog) }
}

describe("users: delete", () => {
	it("confirms in a dialog naming the User, deletes, closes and drops the row after the refetch", async () => {
		const users = usersServer([me, grace])
		let deletedId: string | undefined
		server.use(
			http.delete(apiUrl("/users/:id"), ({ params }) => {
				deletedId = String(params.id)
				users.users = [me]
				return envelope(null)
			}),
		)

		const { user, dialog } = await openDeleteDialog()
		expect(
			dialog.getByText(
				"Grace Hopper (grace@example.com) will be deleted and signed out everywhere: all their Sessions end. This cannot be undone.",
			),
		).toBeInTheDocument()

		await user.click(dialog.getByRole("button", { name: "Delete user" }))

		await waitFor(() => expect(screen.queryByRole("alertdialog")).not.toBeInTheDocument())
		await waitFor(() => expect(screen.queryByText("Grace Hopper")).not.toBeInTheDocument())
		expect(deletedId).toBe(grace.id)
		expect(users.listCalls).toBe(2)
	})

	it("shows the deleting state while the request is in flight", async () => {
		usersServer([me, grace])
		server.use(
			http.delete(apiUrl("/users/:id"), async () => {
				await delay("infinite")
				return envelope(null)
			}),
		)

		const { user, dialog } = await openDeleteDialog()
		await user.click(dialog.getByRole("button", { name: "Delete user" }))

		await waitFor(() =>
			expect(dialog.getByRole("button", { name: "Delete user" })).toHaveAttribute(
				"aria-busy",
				"true",
			),
		)
		expect(dialog.getByRole("button", { name: "Delete user" })).toBeDisabled()
		expect(dialog.getByRole("button", { name: "Cancel" })).toBeDisabled()
	})

	it("shows a server error as an alert in the open dialog and refetches the list", async () => {
		const users = usersServer([me, grace])
		server.use(
			http.delete(apiUrl("/users/:id"), () =>
				errorEnvelope({
					status: 409,
					code: "last_admin",
					title: "Last Admin",
					message: "RowFerry must keep at least one Admin.",
				}),
			),
		)

		const { user, dialog } = await openDeleteDialog()
		await user.click(dialog.getByRole("button", { name: "Delete user" }))

		const alert = await dialog.findByRole("alert")
		expect(within(alert).getByText("Last Admin")).toBeInTheDocument()
		expect(within(alert).getByText("RowFerry must keep at least one Admin.")).toBeInTheDocument()
		expect(screen.getByRole("alertdialog", { name: "Delete Grace Hopper?" })).toBeInTheDocument()
		await waitFor(() => expect(users.listCalls).toBe(2))
	})
})
