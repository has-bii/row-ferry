import { screen, waitFor } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { describe, expect, it } from "vitest"
import { renderApp } from "./render-app"

async function openDemoMenu() {
	const user = userEvent.setup()
	renderApp("/dev/primitives")
	const trigger = await screen.findByRole("button", { name: "Account" })
	await user.click(trigger)
	const menu = await screen.findByRole("menu")
	return { user, trigger, menu }
}

describe("Menu on the dev primitives page", () => {
	it("opens a menu of items from its trigger", async () => {
		await openDemoMenu()

		expect(screen.getByRole("menuitem", { name: "Settings" })).toBeInTheDocument()
		expect(screen.getByRole("menuitem", { name: "Export" })).toHaveAttribute(
			"aria-disabled",
			"true",
		)
		expect(screen.getByRole("menuitem", { name: "Sign out" })).toBeInTheDocument()
	})

	it("closes on Escape and returns focus to the trigger", async () => {
		const { user, trigger } = await openDemoMenu()

		await user.keyboard("{Escape}")

		await waitFor(() => expect(screen.queryByRole("menu")).not.toBeInTheDocument())
		expect(trigger).toHaveFocus()
	})

	it("opens from the keyboard and moves through items with arrow keys", async () => {
		const user = userEvent.setup()
		renderApp("/dev/primitives")
		const trigger = await screen.findByRole("button", { name: "Account" })
		trigger.focus()

		await user.keyboard("{Enter}")
		await screen.findByRole("menu")
		await waitFor(() => expect(screen.getByRole("menuitem", { name: "Settings" })).toHaveFocus())

		await user.keyboard("{ArrowDown}")
		expect(screen.getByRole("menuitem", { name: "Export" })).toHaveFocus()
		await user.keyboard("{ArrowDown}")
		expect(screen.getByRole("menuitem", { name: "Sign out" })).toHaveFocus()
	})

	it("closes on a click outside", async () => {
		const { user } = await openDemoMenu()

		await user.click(screen.getByRole("heading", { name: "Menu" }))

		await waitFor(() => expect(screen.queryByRole("menu")).not.toBeInTheDocument())
	})
})
