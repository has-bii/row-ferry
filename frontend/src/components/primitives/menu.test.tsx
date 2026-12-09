import { render, screen, waitFor } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { describe, expect, it } from "vitest"
import { Menu, MenuContent, MenuItem, MenuSeparator, MenuTrigger } from "./menu"

function renderMenu() {
	render(
		<>
			<p>Outside</p>
			<Menu>
				<MenuTrigger>Account</MenuTrigger>
				<MenuContent>
					<MenuItem value="settings">Settings</MenuItem>
					<MenuItem value="export" disabled>
						Export
					</MenuItem>
					<MenuSeparator />
					<MenuItem value="sign-out" tone="destructive">
						Sign out
					</MenuItem>
				</MenuContent>
			</Menu>
		</>,
	)
	return { user: userEvent.setup(), trigger: screen.getByRole("button", { name: "Account" }) }
}

async function openMenu() {
	const { user, trigger } = renderMenu()
	await user.click(trigger)
	await screen.findByRole("menu")
	return { user, trigger }
}

describe("Menu", () => {
	it("opens a menu of items from its trigger", async () => {
		await openMenu()

		expect(screen.getByRole("menuitem", { name: "Settings" })).toBeInTheDocument()
		expect(screen.getByRole("menuitem", { name: "Export" })).toHaveAttribute(
			"aria-disabled",
			"true",
		)
		expect(screen.getByRole("menuitem", { name: "Sign out" })).toBeInTheDocument()
	})

	it("closes on Escape and returns focus to the trigger", async () => {
		const { user, trigger } = await openMenu()

		await user.keyboard("{Escape}")

		await waitFor(() => expect(screen.queryByRole("menu")).not.toBeInTheDocument())
		expect(trigger).toHaveFocus()
	})

	it("opens from the keyboard and moves through items with arrow keys", async () => {
		const { user, trigger } = renderMenu()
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
		const { user } = await openMenu()

		await user.click(screen.getByText("Outside"))

		await waitFor(() => expect(screen.queryByRole("menu")).not.toBeInTheDocument())
	})
})
