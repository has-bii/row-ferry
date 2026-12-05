import { screen, waitFor, within } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { delay, http } from "msw"
import { describe, expect, it } from "vitest"
import { renderApp } from "./render-app"
import { apiUrl, envelope, errorEnvelope, meReturnsUser, server, signedInUser } from "./server"

const grace = {
	id: "1c7a0e2d-0000-7000-8000-000000000002",
	email: "grace@example.com",
	name: "Grace Hopper",
	role: "admin",
	createdAt: "2026-02-03T12:00:00Z",
}

const me = { ...signedInUser, createdAt: "2026-01-12T12:00:00Z" }

function usersEndpoint(lists: unknown[][]) {
	let calls = 0
	server.use(
		http.get(apiUrl("/users"), () => {
			const list = lists[Math.min(calls, lists.length - 1)]
			calls += 1
			return envelope(list)
		}),
	)
	return { calls: () => calls }
}

async function openDeleteDialog() {
	const user = userEvent.setup()
	renderApp("/users")
	await user.click(await screen.findByRole("button", { name: "Actions for Grace Hopper" }))
	await user.click(await screen.findByRole("menuitem", { name: "Delete" }))
	const dialog = await screen.findByRole("alertdialog", { name: "Delete Grace Hopper?" })
	return { user, dialog: within(dialog) }
}

describe("deleting a User", () => {
	it("confirms in a dialog naming the User, deletes, closes and drops the row after the refetch", async () => {
		server.use(meReturnsUser())
		const users = usersEndpoint([[me, grace], [me]])
		let deletedId: string | undefined
		server.use(
			http.delete(apiUrl("/users/:id"), ({ params }) => {
				deletedId = String(params.id)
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
		expect(screen.getByText("1 User")).toBeInTheDocument()
		expect(deletedId).toBe(grace.id)
		expect(users.calls()).toBe(2)
	})

	it("shows the deleting state while the request is in flight", async () => {
		server.use(meReturnsUser())
		usersEndpoint([[me, grace]])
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
		server.use(meReturnsUser())
		const users = usersEndpoint([[me, grace]])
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
		await waitFor(() => expect(users.calls()).toBe(2))
	})
})
