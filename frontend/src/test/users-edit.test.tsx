import { screen, waitFor, within } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { delay, HttpResponse, http } from "msw"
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

const graceUrl = apiUrl(`/users/${grace.id}`)

function serveUsers(initial: unknown[]) {
	const state = { users: initial, listCalls: 0 }
	server.use(
		meReturnsUser(),
		http.get(apiUrl("/users"), () => {
			state.listCalls += 1
			return envelope(state.users)
		}),
		http.get(apiUrl("/users/:id"), ({ params }) => {
			const found = (state.users as { id: string }[]).find((user) => user.id === params.id)
			return found ? envelope(found) : HttpResponse.error()
		}),
	)
	return state
}

async function openEditDialog() {
	const user = userEvent.setup()
	renderApp("/users")
	await user.click(await screen.findByRole("button", { name: "Actions for Grace Hopper" }))
	await user.click(await screen.findByRole("menuitem", { name: "Edit" }))
	const dialog = within(await screen.findByRole("dialog", { name: "Edit user" }))
	await dialog.findByRole("textbox", { name: "Name" })
	return { user, dialog }
}

describe("edit user", () => {
	it("opens from the row menu with the name and Role filled in and the email read-only", async () => {
		serveUsers([me, grace])
		const { dialog } = await openEditDialog()

		expect(dialog.getByText("Change this User's name and Role.")).toBeInTheDocument()
		expect(dialog.getByRole("textbox", { name: "Name" })).toHaveValue("Grace Hopper")
		const email = dialog.getByRole("textbox", { name: "Email" })
		expect(email).toHaveValue("grace@example.com")
		expect(email).toBeDisabled()
		expect(dialog.getByText("Email can't be changed.")).toBeInTheDocument()
		expect(dialog.getByRole("combobox", { name: "Role" })).toHaveTextContent("Admin")
	})

	it("saves the new name and Role, closes, and shows the refreshed list", async () => {
		const state = serveUsers([me, grace])
		let body: unknown
		server.use(
			http.patch(graceUrl, async ({ request }) => {
				body = await request.json()
				const updated = { ...grace, name: "Grace B. Hopper", role: "member" }
				state.users = [me, updated]
				return envelope(updated)
			}),
		)
		const { user, dialog } = await openEditDialog()
		await waitFor(() => expect(state.listCalls).toBe(1))

		const name = dialog.getByRole("textbox", { name: "Name" })
		await user.clear(name)
		await user.type(name, "Grace B. Hopper")
		await user.click(dialog.getByRole("combobox", { name: "Role" }))
		await user.click(await screen.findByRole("option", { name: "Member" }))
		await user.click(dialog.getByRole("button", { name: "Save" }))

		await waitFor(() =>
			expect(screen.queryByRole("dialog", { name: "Edit user" })).not.toBeInTheDocument(),
		)
		expect(body).toEqual({ name: "Grace B. Hopper", role: "member" })
		expect(await screen.findByText("Grace B. Hopper")).toBeInTheDocument()
		expect(state.listCalls).toBe(2)
	})

	it("resets edited values and errors when reopened", async () => {
		serveUsers([me, grace])
		const { user, dialog } = await openEditDialog()

		await user.clear(dialog.getByRole("textbox", { name: "Name" }))
		await user.click(dialog.getByRole("button", { name: "Save" }))
		expect(await dialog.findByText("Name is required.")).toBeInTheDocument()
		await user.click(dialog.getByRole("button", { name: "Cancel" }))
		await waitFor(() =>
			expect(screen.queryByRole("dialog", { name: "Edit user" })).not.toBeInTheDocument(),
		)

		await user.click(screen.getByRole("button", { name: "Actions for Grace Hopper" }))
		await user.click(await screen.findByRole("menuitem", { name: "Edit" }))
		const reopened = within(await screen.findByRole("dialog", { name: "Edit user" }))
		expect(await reopened.findByRole("textbox", { name: "Name" })).toHaveValue("Grace Hopper")
		expect(reopened.queryByText("Name is required.")).not.toBeInTheDocument()
	})

	it("disables the fields and shows the saving state while the request is in flight", async () => {
		serveUsers([me, grace])
		server.use(
			http.patch(graceUrl, async () => {
				await delay("infinite")
				return HttpResponse.json({})
			}),
		)
		const { user, dialog } = await openEditDialog()

		await user.click(dialog.getByRole("button", { name: "Save" }))

		await waitFor(() => expect(dialog.getByRole("textbox", { name: "Name" })).toBeDisabled())
		expect(dialog.getByRole("button", { name: /save/i })).toHaveAttribute("aria-busy", "true")
		expect(dialog.getByRole("combobox", { name: "Role" })).toHaveAttribute("data-disabled")
	})

	it("shows a server error as an alert in the dialog, keeps the input and refetches the list", async () => {
		const state = serveUsers([me, grace])
		server.use(
			http.patch(graceUrl, () =>
				errorEnvelope({
					status: 409,
					code: "last_admin",
					title: "Last Admin",
					message: "RowFerry must keep at least one Admin.",
				}),
			),
		)
		const { user, dialog } = await openEditDialog()
		await waitFor(() => expect(state.listCalls).toBe(1))

		await user.click(dialog.getByRole("combobox", { name: "Role" }))
		await user.click(await screen.findByRole("option", { name: "Member" }))
		await user.click(dialog.getByRole("button", { name: "Save" }))

		const alert = await dialog.findByRole("alert")
		expect(alert).toHaveTextContent("Last Admin")
		expect(alert).toHaveTextContent("RowFerry must keep at least one Admin.")
		expect(dialog.getByRole("combobox", { name: "Role" })).toHaveTextContent("Member")
		await waitFor(() => expect(state.listCalls).toBe(2))
	})

	it("shows a name field error under the name", async () => {
		serveUsers([me, grace])
		const { user, dialog } = await openEditDialog()

		await user.clear(dialog.getByRole("textbox", { name: "Name" }))
		await user.click(dialog.getByRole("button", { name: "Save" }))

		expect(await dialog.findByText("Name is required.")).toBeInTheDocument()
	})
})
