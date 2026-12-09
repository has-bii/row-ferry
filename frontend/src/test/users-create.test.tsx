import { screen, waitFor, within } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { delay, HttpResponse, http } from "msw"
import { describe, expect, it } from "vitest"
import { renderApp } from "./render-app"
import { apiUrl, envelope, errorEnvelope, meReturnsUser, server, signedInUser } from "./server"

const jane = {
	id: "1c7a0e2d-0000-7000-8000-000000000009",
	email: "jane@example.com",
	name: "Jane Doe",
	role: "admin",
	createdAt: "2026-05-02T12:00:00Z",
}

const usersServer = (initial: unknown[]) => {
	const state = { users: initial, listCalls: 0, created: null as unknown }
	server.use(
		meReturnsUser(),
		http.get(apiUrl("/users"), () => {
			state.listCalls += 1
			return envelope(state.users)
		}),
	)
	return state
}

const openDialog = async () => {
	const user = userEvent.setup()
	await user.click(await screen.findByRole("button", { name: "Add user" }))
	const dialog = within(await screen.findByRole("dialog", { name: "Add user" }))
	return { user, dialog }
}

const fillForm = async (
	user: ReturnType<typeof userEvent.setup>,
	dialog: ReturnType<typeof within>,
	values: {
		name: string
		email: string
		password: string
		confirmPassword?: string
		admin?: boolean
	},
) => {
	await user.type(dialog.getByLabelText("Name"), values.name)
	await user.type(dialog.getByLabelText("Email"), values.email)
	if (values.admin) {
		await user.click(dialog.getByRole("combobox", { name: "Role" }))
		await user.click(await screen.findByRole("option", { name: "Admin" }))
	}
	await user.type(dialog.getByLabelText("Password"), values.password)
	await user.type(
		dialog.getByLabelText("Confirm password"),
		values.confirmPassword ?? values.password,
	)
}

describe("create user", () => {
	it("shows and hides the password with the eye toggle", async () => {
		usersServer([signedInUser])
		renderApp("/users")

		const { user, dialog } = await openDialog()
		const password = dialog.getByLabelText("Password")
		const toggle = dialog.getByRole("button", { name: "Show password" })
		expect(password).toHaveAttribute("type", "password")
		expect(toggle).toHaveAttribute("aria-pressed", "false")

		await user.click(toggle)
		expect(password).toHaveAttribute("type", "text")
		expect(toggle).toHaveAttribute("aria-pressed", "true")

		await user.click(toggle)
		expect(password).toHaveAttribute("type", "password")
	})

	it("names each eye toggle after its field", async () => {
		usersServer([signedInUser])
		renderApp("/users")

		const { user, dialog } = await openDialog()
		const confirm = dialog.getByLabelText("Confirm password")
		await user.click(dialog.getByRole("button", { name: "Show confirm password" }))

		expect(confirm).toHaveAttribute("type", "text")
		expect(dialog.getByLabelText("Password")).toHaveAttribute("type", "password")
	})

	it("creates a User, closes the dialog, shows a Created toast and refetches the list", async () => {
		const state = usersServer([signedInUser])
		server.use(
			http.post(apiUrl("/users"), async ({ request }) => {
				state.created = await request.json()
				state.users = [signedInUser, jane]
				return envelope(jane, 201)
			}),
		)
		renderApp("/users")

		const { user, dialog } = await openDialog()
		await fillForm(user, dialog, {
			name: "Jane Doe",
			email: "jane@example.com",
			password: "correct-horse",
			admin: true,
		})
		await user.click(dialog.getByRole("button", { name: "Add user" }))

		expect(await screen.findByText("Created Jane Doe")).toBeInTheDocument()
		await waitFor(() =>
			expect(screen.queryByRole("dialog", { name: "Add user" })).not.toBeInTheDocument(),
		)
		const table = within(screen.getByRole("table", { name: "Users" }))
		expect(await table.findByText("Jane Doe")).toBeInTheDocument()
		expect(state.created).toEqual({
			name: "Jane Doe",
			email: "jane@example.com",
			role: "admin",
			password: "correct-horse",
		})
	})

	it("shows field errors under their fields without calling the server", async () => {
		usersServer([signedInUser])
		let posted = false
		server.use(
			http.post(apiUrl("/users"), () => {
				posted = true
				return envelope(jane, 201)
			}),
		)
		renderApp("/users")

		const { user, dialog } = await openDialog()
		await fillForm(user, dialog, { name: "Jane Doe", email: "jane@example.com", password: "short" })
		await user.click(dialog.getByRole("button", { name: "Add user" }))

		expect(await dialog.findByText("Password must be 8 to 64 characters.")).toBeInTheDocument()
		expect(posted).toBe(false)
	})

	it("shows a mismatch error under Confirm password without calling the server", async () => {
		usersServer([signedInUser])
		let posted = false
		server.use(
			http.post(apiUrl("/users"), () => {
				posted = true
				return envelope(jane, 201)
			}),
		)
		renderApp("/users")

		const { user, dialog } = await openDialog()
		await fillForm(user, dialog, {
			name: "Jane Doe",
			email: "jane@example.com",
			password: "correct-horse",
			confirmPassword: "correct-horsf",
		})
		await user.click(dialog.getByRole("button", { name: "Add user" }))

		expect(await dialog.findByText("Passwords don't match.")).toBeInTheDocument()
		expect(posted).toBe(false)
	})

	it("shows email already taken as an alert and refetches the list", async () => {
		const state = usersServer([signedInUser])
		server.use(
			http.post(apiUrl("/users"), () =>
				errorEnvelope({
					status: 409,
					code: "email_taken",
					title: "Email already in use",
					message: "Another user already has this email address.",
				}),
			),
		)
		renderApp("/users")

		const { user, dialog } = await openDialog()
		await waitFor(() => expect(state.listCalls).toBe(1))
		await fillForm(user, dialog, {
			name: "Grace Hopper",
			email: "grace@example.com",
			password: "correct-horse",
		})
		await user.click(dialog.getByRole("button", { name: "Add user" }))

		const alert = within(await dialog.findByRole("alert"))
		expect(alert.getByText("Email already in use")).toBeInTheDocument()
		expect(alert.getByText("Another user already has this email address.")).toBeInTheDocument()
		expect(screen.getByRole("dialog", { name: "Add user" })).toBeInTheDocument()
		await waitFor(() => expect(state.listCalls).toBe(2))
	})

	it("maps server field details onto their fields and shows the alert", async () => {
		usersServer([signedInUser])
		server.use(
			http.post(apiUrl("/users"), () =>
				errorEnvelope({
					status: 422,
					code: "validation_failed",
					title: "Check the highlighted fields",
					message: "Some fields are invalid.",
					details: { name: "Name is required." },
				}),
			),
		)
		renderApp("/users")

		const { user, dialog } = await openDialog()
		await fillForm(user, dialog, {
			name: "J",
			email: "jane@example.com",
			password: "correct-horse",
		})
		await user.click(dialog.getByRole("button", { name: "Add user" }))

		expect(await dialog.findByText("Name is required.")).toBeInTheDocument()
		expect(
			within(dialog.getByRole("alert")).getByText("Check the highlighted fields"),
		).toBeInTheDocument()
	})

	it("disables the fields and shows a saving button while the request is in flight", async () => {
		usersServer([signedInUser])
		server.use(
			http.post(apiUrl("/users"), async () => {
				await delay("infinite")
				return envelope(jane, 201)
			}),
		)
		renderApp("/users")

		const { user, dialog } = await openDialog()
		await fillForm(user, dialog, {
			name: "Jane Doe",
			email: "jane@example.com",
			password: "correct-horse",
		})
		await user.click(dialog.getByRole("button", { name: "Add user" }))

		await waitFor(() => expect(dialog.getByLabelText("Name")).toBeDisabled())
		expect(dialog.getByLabelText("Email")).toBeDisabled()
		expect(dialog.getByLabelText("Password")).toBeDisabled()
		const submit = dialog.getByRole("button", { name: "Add user" })
		expect(submit).toBeDisabled()
		expect(submit).toHaveAttribute("aria-busy", "true")
	})

	it("shows other server errors as an alert inside the dialog and refetches the list", async () => {
		const state = usersServer([signedInUser])
		server.use(
			http.post(apiUrl("/users"), () =>
				errorEnvelope({
					status: 500,
					code: "internal",
					title: "Something went wrong",
					message: "Try again in a moment.",
				}),
			),
		)
		renderApp("/users")

		const { user, dialog } = await openDialog()
		await waitFor(() => expect(state.listCalls).toBe(1))
		await fillForm(user, dialog, {
			name: "Jane Doe",
			email: "jane@example.com",
			password: "correct-horse",
		})
		await user.click(dialog.getByRole("button", { name: "Add user" }))

		const alert = within(await dialog.findByRole("alert"))
		expect(alert.getByText("Something went wrong")).toBeInTheDocument()
		expect(alert.getByText("Try again in a moment.")).toBeInTheDocument()
		expect(dialog.getByLabelText("Name")).toHaveValue("Jane Doe")
		await waitFor(() => expect(state.listCalls).toBe(2))
	})

	it("shows a connection alert when the server cannot be reached", async () => {
		usersServer([signedInUser])
		server.use(http.post(apiUrl("/users"), () => HttpResponse.error()))
		renderApp("/users")

		const { user, dialog } = await openDialog()
		await fillForm(user, dialog, {
			name: "Jane Doe",
			email: "jane@example.com",
			password: "correct-horse",
		})
		await user.click(dialog.getByRole("button", { name: "Add user" }))

		const alert = within(await dialog.findByRole("alert"))
		expect(alert.getByText("Can't reach RowFerry")).toBeInTheDocument()
		expect(alert.getByText("Check your connection and try again.")).toBeInTheDocument()
	})
})
